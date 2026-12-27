package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"hyper/internal/auth"
	"hyper/internal/db"
	"hyper/internal/httperr"
	"hyper/internal/settings"
)

// Me is the logged-in user, as returned by GET /api/me.
type Me struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	Region   string `json:"region"`
	Language string `json:"language"`
	// TimeZone is an IANA name like Europe/Berlin, empty until set; empty means the instance time zone.
	TimeZone string `json:"timeZone"`
	// HasFeed is true once the user created a Feed URL.
	HasFeed bool `json:"hasFeed"`
	// HasPassword is false for a user who only logs in through OIDC.
	HasPassword bool `json:"hasPassword"`
	// NeedsPassword is true when PUT /api/me/password must carry the current password.
	NeedsPassword bool `json:"needsPassword"`
	// Picture is the URL of the user's picture, empty without one; it changes with every upload.
	Picture string `json:"picture"`
}

func (a API) me(w http.ResponseWriter, r *http.Request) {
	a.writeMe(w, r, auth.User(r.Context()))
}

func (a API) writeMe(w http.ResponseWriter, r *http.Request, u db.User) {
	region, err := a.region(r.Context(), u)
	if err != nil {
		httperr.Internal(w, r, err)
		return
	}
	lang, _, err := a.Settings.Language(r.Context(), u)
	if err != nil {
		httperr.Internal(w, r, err)
		return
	}
	picture := ""
	switch version, err := a.Q.GetUserPictureVersion(r.Context(), u.ID); {
	case err == nil:
		picture = "/api/me/picture?v=" + version
	case !errors.Is(err, sql.ErrNoRows):
		httperr.Internal(w, r, fmt.Errorf("get picture of user %d: %w", u.ID, err))
		return
	}
	writeJSON(w, Me{
		Username: u.Username, Role: u.Role, Region: region, Language: lang, TimeZone: u.TimeZone.String, HasFeed: u.FeedTokenHash != nil,
		HasPassword: u.PasswordHash.Valid, NeedsPassword: auth.NeedsPassword(r.Context()), Picture: picture,
	})
}

func (a API) region(ctx context.Context, u db.User) (string, error) {
	if u.Region.Valid {
		return u.Region.String, nil
	}
	return a.Settings.Get(ctx, "default_region")
}

var regionPattern = regexp.MustCompile(`^[A-Z]{2}$`)

type mePatch struct {
	Username *string `json:"username"`
	Region   *string `json:"region"`
	Language *string `json:"language"`
	TimeZone *string `json:"timeZone"`
}

// patchMe changes the user's own preferences; omitted fields stay unchanged.
func (a API) patchMe(w http.ResponseWriter, r *http.Request) {
	var p mePatch
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	u := auth.User(r.Context())
	if p.Username != nil {
		name := strings.TrimSpace(*p.Username)
		if name == "" || utf8.RuneCountInString(name) > 64 || strings.ContainsFunc(name, func(c rune) bool { return !unicode.IsPrint(c) }) {
			http.Error(w, "username must be 1 to 64 printable characters", http.StatusBadRequest)
			return
		}
		err := a.Q.SetUsername(r.Context(), db.SetUsernameParams{Username: name, ID: u.ID})
		if err != nil && strings.Contains(err.Error(), "users.username") {
			http.Error(w, "this username is taken", http.StatusConflict)
			return
		}
		if err != nil {
			httperr.Internal(w, r, fmt.Errorf("set username of user %d: %w", u.ID, err))
			return
		}
		u.Username = name
	}
	if p.Region != nil {
		if !regionPattern.MatchString(*p.Region) {
			http.Error(w, "region must be a two-letter country code like US", http.StatusBadRequest)
			return
		}
		if err := a.Q.SetUserRegion(r.Context(), db.SetUserRegionParams{Region: sql.NullString{String: *p.Region, Valid: true}, ID: u.ID}); err != nil {
			httperr.Internal(w, r, fmt.Errorf("set region of user %d: %w", u.ID, err))
			return
		}
		u.Region = sql.NullString{String: *p.Region, Valid: true}
	}
	if p.Language != nil {
		if err := settings.ValidLanguage(*p.Language); err != nil {
			http.Error(w, "language "+err.Error(), http.StatusBadRequest)
			return
		}
		if err := a.Q.SetUserLanguage(r.Context(), db.SetUserLanguageParams{Lang: sql.NullString{String: *p.Language, Valid: true}, ID: u.ID}); err != nil {
			httperr.Internal(w, r, fmt.Errorf("set language of user %d: %w", u.ID, err))
			return
		}
		u.Lang = sql.NullString{String: *p.Language, Valid: true}
	}
	if p.TimeZone != nil {
		// LoadLocation also accepts "" and "Local", which are not IANA names.
		if _, err := time.LoadLocation(*p.TimeZone); err != nil || *p.TimeZone == "" || *p.TimeZone == "Local" {
			http.Error(w, "timeZone must be an IANA time zone like Europe/Berlin", http.StatusBadRequest)
			return
		}
		if err := a.Q.SetUserTimeZone(r.Context(), db.SetUserTimeZoneParams{TimeZone: sql.NullString{String: *p.TimeZone, Valid: true}, ID: u.ID}); err != nil {
			httperr.Internal(w, r, fmt.Errorf("set time zone of user %d: %w", u.ID, err))
			return
		}
		u.TimeZone = sql.NullString{String: *p.TimeZone, Valid: true}
	}
	a.writeMe(w, r, u)
}
