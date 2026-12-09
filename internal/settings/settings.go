// Package settings stores instance settings in SQLite with per-field env override and write-only secrets (ADR 0001).
package settings

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"time"

	"hyper/internal/db"
)

// Def describes one setting. Validate returns a fixed reason, never the value, so secrets stay out of errors.
type Def struct {
	Key      string
	Env      string
	Secret   bool
	Default  string
	Validate func(string) error
}

var Defs = []Def{
	{Key: "oidc_issuer", Env: "HYPER_OIDC_ISSUER", Validate: optionalURL},
	{Key: "oidc_client_id", Env: "HYPER_OIDC_CLIENT_ID"},
	{Key: "oidc_client_secret", Env: "HYPER_OIDC_CLIENT_SECRET", Secret: true},
	{Key: "oidc_allowed_group", Env: "HYPER_OIDC_ALLOWED_GROUP"},
	{Key: "default_region", Env: "HYPER_DEFAULT_REGION", Default: "US", Validate: match(`^[A-Z]{2}$`, "must be a two-letter country code like US")},
	{Key: "default_language", Env: "HYPER_DEFAULT_LANGUAGE", Default: "en", Validate: match(`^[a-z]{2}(-[A-Z]{2})?$`, "must be a language code like en or pt-BR")},
	{Key: "sync_daily_interval", Env: "HYPER_SYNC_DAILY_INTERVAL", Default: "24h", Validate: interval},
	{Key: "sync_weekly_interval", Env: "HYPER_SYNC_WEEKLY_INTERVAL", Default: "168h", Validate: interval},
	{Key: "sync_monthly_interval", Env: "HYPER_SYNC_MONTHLY_INTERVAL", Default: "720h", Validate: interval},
	{Key: "removed_grace_days", Env: "HYPER_REMOVED_GRACE_DAYS", Default: "30", Validate: positiveInt},
	{Key: "image_cache_cap_mb", Env: "HYPER_IMAGE_CACHE_CAP_MB", Default: "2048", Validate: positiveInt},
	{Key: "tmdb_api_key", Env: "HYPER_TMDB_API_KEY", Secret: true},
	{Key: "igdb_client_id", Env: "HYPER_IGDB_CLIENT_ID"},
	{Key: "igdb_client_secret", Env: "HYPER_IGDB_CLIENT_SECRET", Secret: true},
}

var (
	ErrUnknown = errors.New("unknown setting")
	ErrLocked  = errors.New("set by environment")
	ErrInvalid = errors.New("invalid value")
)

// Setting is one setting as GET /api/settings returns it; secrets carry no Value.
type Setting struct {
	Key    string  `json:"key"`
	Value  *string `json:"value,omitempty"`
	Secret bool    `json:"secret"`
	Set    bool    `json:"set"`
	Locked bool    `json:"locked"`
	Source string  `json:"source"`
	Env    string  `json:"env"`
}

// Store reads settings on every call, so changes apply without restart.
type Store struct {
	DB     *sql.DB
	Getenv func(string) string
}

func find(key string) (Def, bool) {
	for _, d := range Defs {
		if d.Key == key {
			return d, true
		}
	}
	return Def{}, false
}

func (s Store) stored(ctx context.Context) (map[string]string, error) {
	rows, err := db.New(s.DB).ListSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("list settings: %w", err)
	}
	m := make(map[string]string, len(rows))
	for _, r := range rows {
		m[r.Key] = r.Value
	}
	return m, nil
}

func (s Store) resolve(d Def, stored map[string]string) (value, source string) {
	if v := s.Getenv(d.Env); v != "" {
		return v, "env"
	}
	if v, ok := stored[d.Key]; ok {
		return v, "database"
	}
	return d.Default, "default"
}

// Get returns the effective value of key, secrets included; callers must not log or return it.
func (s Store) Get(ctx context.Context, key string) (string, error) {
	d, ok := find(key)
	if !ok {
		return "", fmt.Errorf("%s: %w", key, ErrUnknown)
	}
	stored, err := s.stored(ctx)
	if err != nil {
		return "", err
	}
	v, _ := s.resolve(d, stored)
	return v, nil
}

// List returns every setting in Defs order, with secret values withheld.
func (s Store) List(ctx context.Context) ([]Setting, error) {
	stored, err := s.stored(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Setting, 0, len(Defs))
	for _, d := range Defs {
		v, src := s.resolve(d, stored)
		st := Setting{Key: d.Key, Secret: d.Secret, Set: v != "", Locked: src == "env", Source: src, Env: d.Env}
		if !d.Secret {
			st.Value = &v
		}
		out = append(out, st)
	}
	return out, nil
}

// Update applies all changes in one transaction or none; a nil value resets the setting to its default.
func (s Store) Update(ctx context.Context, changes map[string]*string) error {
	if err := s.Check(changes); err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("update settings: %w", err)
	}
	defer tx.Rollback()
	q := db.New(tx)
	for key, v := range changes {
		if v == nil {
			err = q.DeleteSetting(ctx, key)
		} else {
			err = q.UpsertSetting(ctx, db.UpsertSettingParams{Key: key, Value: *v})
		}
		if err != nil {
			return fmt.Errorf("update setting %s: %w", key, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("update settings: %w", err)
	}
	return nil
}

// Check reports whether Update would accept changes, without applying them.
func (s Store) Check(changes map[string]*string) error {
	for key, v := range changes {
		d, ok := find(key)
		if !ok {
			return fmt.Errorf("%s: %w", key, ErrUnknown)
		}
		if s.Getenv(d.Env) != "" {
			return fmt.Errorf("%s: %w %s", key, ErrLocked, d.Env)
		}
		if v != nil && d.Validate != nil {
			if err := d.Validate(*v); err != nil {
				if d.Secret {
					return fmt.Errorf("%s: %w", key, ErrInvalid)
				}
				return fmt.Errorf("%s: %w: %v", key, ErrInvalid, err)
			}
		}
	}
	return nil
}

func match(pattern, reason string) func(string) error {
	re := regexp.MustCompile(pattern)
	return func(v string) error {
		if !re.MatchString(v) {
			return errors.New(reason)
		}
		return nil
	}
}

func optionalURL(v string) error {
	if v == "" {
		return nil
	}
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("must be an absolute http(s) URL")
	}
	return nil
}

func interval(v string) error {
	d, err := time.ParseDuration(v)
	if err != nil || d < time.Minute {
		return errors.New("must be a duration of at least 1m, like 24h")
	}
	return nil
}

func positiveInt(v string) error {
	if n, err := strconv.Atoi(v); err != nil || n < 1 {
		return errors.New("must be a whole number of at least 1")
	}
	return nil
}
