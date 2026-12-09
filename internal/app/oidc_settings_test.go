package app_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"hyper/internal/apptest"
	"hyper/internal/httpapi"
)

func issuerSettings(iss *apptest.Issuer) map[string]string {
	return map[string]string{"oidc_issuer": iss.URL, "oidc_client_id": iss.ClientID, "oidc_client_secret": iss.ClientSecret}
}

// startOIDCTest posts new OIDC settings and returns the response and the test login URL.
func startOIDCTest(t *testing.T, a *apptest.App, admin *http.Cookie, body any) (*httptest.ResponseRecorder, string) {
	t.Helper()
	res := a.Do(t, http.MethodPost, "/api/settings/oidc", body, admin)
	var out httpapi.OIDCTest
	if res.Code == http.StatusOK {
		if err := json.Unmarshal(res.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
	}
	return res, out.URL
}

func TestOIDCSettingsSaveAfterTestLogin(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)
	iss := apptest.NewIssuer(t, a.Clock.Now)

	res, url := startOIDCTest(t, a, admin, issuerSettings(iss))
	if res.Code != http.StatusOK || url == "" {
		t.Fatalf("start: status %d: %s", res.Code, res.Body)
	}
	if v := value(getSettings(t, a, admin)["oidc_issuer"]); v != "" {
		t.Fatalf("oidc_issuer = %q before test login, want unchanged", v)
	}

	cb := a.Callback(t, iss, url, res.Result().Cookies(), map[string]any{"sub": "admin-sub"}, admin)
	if cb.Code != http.StatusFound || cb.Header().Get("Location") != "/admin?oidc=saved" {
		t.Fatalf("callback: status %d, Location %q, want 302 to the admin page: %s", cb.Code, cb.Header().Get("Location"), cb.Body)
	}
	got := getSettings(t, a, admin)
	if value(got["oidc_issuer"]) != iss.URL || value(got["oidc_client_id"]) != iss.ClientID || !got["oidc_client_secret"].Set {
		t.Fatalf("settings not saved: %+v", got)
	}
	if res := a.OIDCLogin(t, iss, map[string]any{"sub": "u-1", "preferred_username": "alice"}); apptest.SessionCookie(res) == nil {
		t.Fatalf("login with saved settings: status %d: %s", res.Code, res.Body)
	}
}

func TestOIDCSettingsFailedTestLoginChangesNothing(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)
	iss := apptest.NewIssuer(t, a.Clock.Now)
	s := issuerSettings(iss)
	s["oidc_client_secret"] = "typo"

	res, url := startOIDCTest(t, a, admin, s)
	if res.Code != http.StatusOK {
		t.Fatalf("start: status %d: %s", res.Code, res.Body)
	}
	if cb := a.Callback(t, iss, url, res.Result().Cookies(), map[string]any{"sub": "admin-sub"}, admin); cb.Code != http.StatusUnauthorized {
		t.Fatalf("callback: status %d, want 401: %s", cb.Code, cb.Body)
	}
	if got := getSettings(t, a, admin); value(got["oidc_issuer"]) != "" || got["oidc_client_secret"].Set {
		t.Fatalf("settings changed after failed test login: %+v", got)
	}
}

func TestOIDCSettingsRequireDiscovery(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()

	for _, body := range []map[string]string{
		{"oidc_issuer": dead.URL, "oidc_client_id": "hyper"},
		{"oidc_issuer": "not a url"},
		{"oidc_issuer": "https://id.example.com", "default_region": "DE"},
	} {
		if res, _ := startOIDCTest(t, a, admin, body); res.Code != http.StatusBadRequest {
			t.Errorf("start %v: status %d, want 400: %s", body, res.Code, res.Body)
		}
	}
	if code, body := patchSettings(t, a, admin, map[string]string{"oidc_issuer": "https://id.example.com"}); code != http.StatusBadRequest {
		t.Errorf("patch oidc_issuer: status %d, want 400: %s", code, body)
	}
	if v := value(getSettings(t, a, admin)["oidc_issuer"]); v != "" {
		t.Errorf("oidc_issuer = %q, want unchanged", v)
	}
}

func TestOIDCSettingsAdminOnly(t *testing.T) {
	a := apptest.New(t)
	iss := apptest.NewIssuer(t, a.Clock.Now)
	a.CreateLocalUser(t, "bob", "bob-password", "user")
	if res, _ := startOIDCTest(t, a, a.Login(t, "bob", "bob-password"), issuerSettings(iss)); res.Code != http.StatusForbidden {
		t.Fatalf("status %d, want 403", res.Code)
	}
}
