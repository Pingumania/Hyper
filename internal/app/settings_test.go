package app_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"hyper/internal/apptest"
)

type setting struct {
	Key    string  `json:"key"`
	Value  *string `json:"value"`
	Secret bool    `json:"secret"`
	Set    bool    `json:"set"`
	Locked bool    `json:"locked"`
	Source string  `json:"source"`
	Env    string  `json:"env"`
}

func getSettings(t *testing.T, a *apptest.App, session *http.Cookie) map[string]setting {
	t.Helper()
	res := a.Do(t, http.MethodGet, "/api/settings", nil, session)
	if res.Code != http.StatusOK {
		t.Fatalf("get settings: status %d: %s", res.Code, res.Body)
	}
	var list []setting
	if err := json.Unmarshal(res.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	m := map[string]setting{}
	for _, s := range list {
		m[s.Key] = s
	}
	return m
}

func value(s setting) string {
	if s.Value == nil {
		return "<nil>"
	}
	return *s.Value
}

func TestSettingsDefaults(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)

	got := getSettings(t, a, admin)

	want := map[string]string{
		"oidc_issuer":           "",
		"oidc_client_id":        "",
		"oidc_allowed_group":    "",
		"igdb_client_id":        "",
		"default_region":        "US",
		"default_language":      "en",
		"sync_daily_interval":   "24h",
		"sync_weekly_interval":  "168h",
		"sync_monthly_interval": "720h",
		"removed_grace_days":    "30",
		"image_cache_cap_mb":    "2048",
	}
	for k, v := range want {
		s, ok := got[k]
		if !ok {
			t.Errorf("%s missing", k)
			continue
		}
		if value(s) != v || s.Secret || s.Locked || s.Source != "default" {
			t.Errorf("%s = %+v (value %q), want default %q", k, s, value(s), v)
		}
	}
	for _, k := range []string{"oidc_client_secret", "tmdb_api_key", "igdb_client_secret"} {
		s, ok := got[k]
		if !ok {
			t.Errorf("%s missing", k)
			continue
		}
		if s.Value != nil || !s.Secret || s.Set {
			t.Errorf("%s = %+v, want unset secret without value", k, s)
		}
	}
	if s := got["tmdb_api_key"]; s.Env != "HYPER_TMDB_API_KEY" {
		t.Errorf("tmdb_api_key env = %q", s.Env)
	}
}

func TestSettingsAreAdminOnly(t *testing.T) {
	a := apptest.New(t)
	a.CreateLocalUser(t, "bob", "bob-password", "user")
	bob := a.Login(t, "bob", "bob-password")

	if res := a.Do(t, http.MethodGet, "/api/settings", nil, bob); res.Code != http.StatusForbidden {
		t.Errorf("get: status %d, want 403", res.Code)
	}
	if res := a.Do(t, http.MethodPatch, "/api/settings", map[string]string{"default_region": "DE"}, bob); res.Code != http.StatusForbidden {
		t.Errorf("patch: status %d, want 403", res.Code)
	}
	if res := a.Do(t, http.MethodGet, "/api/settings", nil, nil); res.Code != http.StatusUnauthorized {
		t.Errorf("anonymous get: status %d, want 401", res.Code)
	}
}

func patchSettings(t *testing.T, a *apptest.App, session *http.Cookie, body any) (int, string) {
	t.Helper()
	res := a.Do(t, http.MethodPatch, "/api/settings", body, session)
	return res.Code, res.Body.String()
}

func TestSettingsChangeApplyImmediately(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)

	code, body := patchSettings(t, a, admin, map[string]string{"default_region": "DE", "sync_daily_interval": "12h", "oidc_issuer": "https://id.example.com"})
	if code != http.StatusOK {
		t.Fatalf("patch: status %d: %s", code, body)
	}

	got := getSettings(t, a, admin)
	if s := got["default_region"]; value(s) != "DE" || s.Source != "database" {
		t.Errorf("default_region = %+v (value %q)", s, value(s))
	}
	if s := got["sync_daily_interval"]; value(s) != "12h" {
		t.Errorf("sync_daily_interval = %q", value(s))
	}
	if s := got["oidc_issuer"]; value(s) != "https://id.example.com" {
		t.Errorf("oidc_issuer = %q", value(s))
	}

	code, body = patchSettings(t, a, admin, map[string]any{"default_region": nil})
	if code != http.StatusOK {
		t.Fatalf("reset: status %d: %s", code, body)
	}
	if s := getSettings(t, a, admin)["default_region"]; value(s) != "US" || s.Source != "default" {
		t.Errorf("after reset default_region = %+v (value %q)", s, value(s))
	}
}

func TestInvalidSettingsChangeNothing(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)

	for _, body := range []map[string]string{
		{"default_region": "DE", "removed_grace_days": "soon"},
		{"default_region": "DE", "no_such_setting": "x"},
		{"default_region": "germany"},
		{"sync_weekly_interval": "0s"},
		{"oidc_issuer": "not a url"},
	} {
		if code, res := patchSettings(t, a, admin, body); code != http.StatusBadRequest {
			t.Errorf("patch %v: status %d, want 400: %s", body, code, res)
		}
	}
	if s := getSettings(t, a, admin)["default_region"]; value(s) != "US" {
		t.Errorf("default_region = %q, want unchanged US", value(s))
	}
}

func TestEnvSettingIsLocked(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)
	if code, body := patchSettings(t, a, admin, map[string]string{"default_language": "fr"}); code != http.StatusOK {
		t.Fatalf("patch: status %d: %s", code, body)
	}
	a.Env["HYPER_DEFAULT_LANGUAGE"] = "de"
	a.Env["HYPER_TMDB_API_KEY"] = "env-tmdb-key"

	got := getSettings(t, a, admin)
	if s := got["default_language"]; value(s) != "de" || !s.Locked || s.Source != "env" || s.Env != "HYPER_DEFAULT_LANGUAGE" {
		t.Errorf("default_language = %+v (value %q)", s, value(s))
	}
	if s := got["tmdb_api_key"]; s.Value != nil || !s.Set || !s.Locked || s.Source != "env" {
		t.Errorf("tmdb_api_key = %+v", s)
	}

	for _, body := range []map[string]any{{"default_language": "it"}, {"default_language": nil}, {"tmdb_api_key": "other"}} {
		code, res := patchSettings(t, a, admin, body)
		if code != http.StatusConflict {
			t.Errorf("patch %v: status %d, want 409", body, code)
		}
		if strings.Contains(res, "env-tmdb-key") {
			t.Errorf("patch %v: response leaks env secret: %s", body, res)
		}
	}
	if s := getSettings(t, a, admin)["default_language"]; value(s) != "de" {
		t.Errorf("default_language = %q after locked patch", value(s))
	}
}

func TestSecretsAreWriteOnly(t *testing.T) {
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	a := apptest.New(t)
	admin := a.LoginAdmin(t)
	const secret = "tmdb-secret-value-123"

	var bodies []string
	code, body := patchSettings(t, a, admin, map[string]string{"tmdb_api_key": secret, "oidc_client_secret": secret, "igdb_client_secret": secret})
	if code != http.StatusOK {
		t.Fatalf("patch: status %d: %s", code, body)
	}
	bodies = append(bodies, body)
	_, body = patchSettings(t, a, admin, map[string]string{"tmdb_api_key": secret + "2", "removed_grace_days": secret})
	bodies = append(bodies, body)
	res := a.Do(t, http.MethodGet, "/api/settings", nil, admin)
	bodies = append(bodies, res.Body.String())

	for _, b := range append(bodies, logs.String()) {
		if strings.Contains(b, secret) {
			t.Errorf("secret leaked: %s", b)
		}
	}
	got := getSettings(t, a, admin)
	for _, k := range []string{"tmdb_api_key", "oidc_client_secret", "igdb_client_secret"} {
		if s := got[k]; s.Value != nil || !s.Set || s.Source != "database" {
			t.Errorf("%s = %+v, want set secret without value", k, s)
		}
	}

	if code, body := patchSettings(t, a, admin, map[string]any{"tmdb_api_key": nil}); code != http.StatusOK {
		t.Fatalf("clear: status %d: %s", code, body)
	}
	if s := getSettings(t, a, admin)["tmdb_api_key"]; s.Set {
		t.Errorf("tmdb_api_key still set after clear")
	}
}
