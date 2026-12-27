package main

import (
	"bytes"
	"context"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"hyper/internal/apptest"
)

func TestResetOIDC(t *testing.T) {
	a := apptest.New(t)
	iss := apptest.NewIssuer(t, a.Clock.Now)
	// An OIDC admin with no password, so the link is the only way in once OIDC is cleared.
	a.UseIssuer(iss)
	a.OIDCLogin(t, iss, map[string]any{"sub": "admin-sub", "preferred_username": "root"})
	if _, err := a.DB.Exec(`UPDATE users SET role = 'admin' WHERE oidc_sub = 'admin-sub'`); err != nil {
		t.Fatal(err)
	}
	clear(a.Env)
	if _, err := a.DB.Exec(`INSERT INTO settings (key, value) VALUES ('oidc_issuer', 'https://broken.example.com'), ('oidc_client_secret', 's'), ('default_region', 'DE')`); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := resetOIDC(context.Background(), a.DB, func(string) string { return "" }, apptest.PublicURL, a.Clock.Now, &out); err != nil {
		t.Fatal(err)
	}
	link := regexp.MustCompile(regexp.QuoteMeta(apptest.PublicURL) + `\S+`).FindString(out.String())
	if link == "" {
		t.Fatalf("no login link in output: %s", out.String())
	}
	path := strings.TrimPrefix(link, apptest.PublicURL)

	res := a.Do(t, http.MethodGet, path, nil, nil)
	session := apptest.SessionCookie(res)
	if res.Code != http.StatusFound || session == nil {
		t.Fatalf("link: status %d: %s", res.Code, res.Body)
	}
	me := a.Do(t, http.MethodGet, "/api/me", nil, session)
	if !strings.Contains(me.Body.String(), `"username":"root"`) {
		t.Fatalf("me: %s", me.Body)
	}
	settings := a.Do(t, http.MethodGet, "/api/settings", nil, session).Body.String()
	if strings.Contains(settings, "broken.example.com") || !strings.Contains(settings, `"value":"DE"`) {
		t.Errorf("settings after reset: %s", settings)
	}
	if a.Do(t, http.MethodGet, "/api/auth/oidc/login", nil, nil).Code != http.StatusNotFound {
		t.Error("OIDC login still configured")
	}

	if res := a.Do(t, http.MethodGet, path, nil, nil); apptest.SessionCookie(res) != nil {
		t.Error("link worked twice")
	}
}

func TestLoginLinkSetsAForgottenPassword(t *testing.T) {
	a := apptest.New(t)
	a.CreateLocalUser(t, "admin", "forgotten-password", "admin")
	var out bytes.Buffer
	if err := resetOIDC(context.Background(), a.DB, func(string) string { return "" }, apptest.PublicURL, a.Clock.Now, &out); err != nil {
		t.Fatal(err)
	}
	path := strings.TrimPrefix(regexp.MustCompile(`https://\S+`).FindString(out.String()), apptest.PublicURL)
	session := apptest.SessionCookie(a.Do(t, http.MethodGet, path, nil, nil))
	set := func(password string) int {
		return a.Do(t, http.MethodPut, "/api/me/password", map[string]string{"new": password}, session).Code
	}

	if code := set("new-password"); code != http.StatusNoContent {
		t.Fatalf("status %d", code)
	}
	a.Login(t, "admin", "new-password")
	if code := set("another-password"); code != http.StatusForbidden {
		t.Errorf("second change without the current password: status %d", code)
	}
}

func TestResetOIDCLinkExpires(t *testing.T) {
	a := apptest.New(t)
	a.CreateLocalUser(t, "admin", "admin-password", "admin")
	var out bytes.Buffer
	if err := resetOIDC(context.Background(), a.DB, func(string) string { return "" }, apptest.PublicURL, a.Clock.Now, &out); err != nil {
		t.Fatal(err)
	}
	path := strings.TrimPrefix(regexp.MustCompile(`https://\S+`).FindString(out.String()), apptest.PublicURL)
	a.Clock.Advance(time.Hour)
	if res := a.Do(t, http.MethodGet, path, nil, nil); res.Code != http.StatusUnauthorized || apptest.SessionCookie(res) != nil {
		t.Fatalf("expired link: status %d", res.Code)
	}
}
