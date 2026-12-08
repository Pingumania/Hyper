package app_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"hyper/internal/apptest"
	"hyper/internal/httpapi"
)

func me(t *testing.T, a *apptest.App, session *http.Cookie) (int, httpapi.Me) {
	t.Helper()
	res := a.Do(t, http.MethodGet, "/api/me", nil, session)
	var m httpapi.Me
	if res.Code == http.StatusOK {
		if err := json.NewDecoder(res.Body).Decode(&m); err != nil {
			t.Fatal(err)
		}
	}
	return res.Code, m
}

func TestOIDCLoginCreatesUserOnFirstLogin(t *testing.T) {
	a := apptest.New(t)
	iss := apptest.NewIssuer(t, a.Clock.Now)
	a.UseIssuer(iss)

	res := a.OIDCLogin(t, iss, map[string]any{"sub": "u-1", "preferred_username": "alice"})
	if res.Code != http.StatusFound || res.Header().Get("Location") != "/" {
		t.Fatalf("callback: status %d, location %q: %s", res.Code, res.Header().Get("Location"), res.Body)
	}
	session := apptest.SessionCookie(res)
	if session == nil {
		t.Fatal("no session cookie")
	}
	code, m := me(t, a, session)
	if code != http.StatusOK || m != (httpapi.Me{Username: "alice", Role: "user", Region: "US", Language: "en"}) {
		t.Fatalf("me = %d %+v", code, m)
	}

	again := apptest.SessionCookie(a.OIDCLogin(t, iss, map[string]any{"sub": "u-1", "preferred_username": "alice"}))
	if code, m2 := me(t, a, again); code != http.StatusOK || m2 != m {
		t.Fatalf("second login me = %d %+v, want same user", code, m2)
	}
}

func TestOIDCLoginAllowedGroup(t *testing.T) {
	a := apptest.New(t)
	iss := apptest.NewIssuer(t, a.Clock.Now)
	a.UseIssuer(iss)
	a.Env["HYPER_OIDC_ALLOWED_GROUP"] = "family"

	res := a.OIDCLogin(t, iss, map[string]any{"sub": "u-1", "preferred_username": "eve", "groups": []string{"guests"}})
	if res.Code != http.StatusForbidden || apptest.SessionCookie(res) != nil || !strings.Contains(res.Body.String(), "not in the group") {
		t.Fatalf("non-member: status %d: %s", res.Code, res.Body)
	}
	res = a.OIDCLogin(t, iss, map[string]any{"sub": "u-2", "preferred_username": "bob", "groups": []string{"guests", "family"}})
	if res.Code != http.StatusFound || apptest.SessionCookie(res) == nil {
		t.Fatalf("member: status %d: %s", res.Code, res.Body)
	}
}

func TestOIDCLoginRefusesDisabledUser(t *testing.T) {
	a := apptest.New(t)
	iss := apptest.NewIssuer(t, a.Clock.Now)
	a.UseIssuer(iss)
	claims := map[string]any{"sub": "u-1", "preferred_username": "alice"}
	a.OIDCLogin(t, iss, claims)
	// No admin users API exists yet, so the arrange step disables the user directly.
	if _, err := a.DB.Exec(`UPDATE users SET disabled = 1 WHERE oidc_sub = 'u-1'`); err != nil {
		t.Fatal(err)
	}

	res := a.OIDCLogin(t, iss, claims)
	if res.Code != http.StatusForbidden || apptest.SessionCookie(res) != nil || !strings.Contains(res.Body.String(), "disabled") {
		t.Fatalf("status %d: %s", res.Code, res.Body)
	}
}

func TestOIDCLoginTakenUsernameFallsBack(t *testing.T) {
	a := apptest.New(t)
	iss := apptest.NewIssuer(t, a.Clock.Now)
	a.UseIssuer(iss)
	a.CreateLocalUser(t, "admin", "pw-pw-pw-pw", "admin")

	res := a.OIDCLogin(t, iss, map[string]any{"sub": "u-1", "preferred_username": "admin", "email": "a@example.com"})
	if code, m := me(t, a, apptest.SessionCookie(res)); code != http.StatusOK || m != (httpapi.Me{Username: "a@example.com", Role: "user", Region: "US", Language: "en"}) {
		t.Fatalf("me = %d %+v", code, m)
	}
}

func TestOIDCLoginRejectsExpiredIDToken(t *testing.T) {
	a := apptest.New(t)
	// The issuer's clock runs two hours behind, so every ID token it signs has already expired.
	iss := apptest.NewIssuer(t, func() time.Time { return a.Clock.Now().Add(-2 * time.Hour) })
	a.UseIssuer(iss)

	res := a.OIDCLogin(t, iss, map[string]any{"sub": "u-1"})
	if res.Code != http.StatusUnauthorized || apptest.SessionCookie(res) != nil {
		t.Fatalf("status %d: %s", res.Code, res.Body)
	}
}

func TestOIDCLoginRejectsForgedState(t *testing.T) {
	a := apptest.New(t)
	iss := apptest.NewIssuer(t, a.Clock.Now)
	a.UseIssuer(iss)

	start := a.Do(t, http.MethodGet, "/api/auth/oidc/login", nil, nil)
	// The attacker's browser never received the state cookie.
	res := a.Callback(t, iss, start.Header().Get("Location"), nil, map[string]any{"sub": "u-1"}, nil)
	if res.Code != http.StatusBadRequest || apptest.SessionCookie(res) != nil {
		t.Fatalf("status %d, want 400 and no session", res.Code)
	}
}
