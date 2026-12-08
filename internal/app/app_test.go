package app_test

import (
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"hyper/internal/apptest"
)

func TestAPIWithoutSessionIs401(t *testing.T) {
	a := apptest.New(t)

	res := a.Do(t, http.MethodGet, "/api/me", nil, nil)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", res.Code)
	}
}

func TestLocalAdminLogin(t *testing.T) {
	a := apptest.New(t)
	a.CreateLocalUser(t, "admin", "s3cret-pass", "admin")

	session := a.Login(t, "admin", "s3cret-pass")

	if !session.HttpOnly || !session.Secure || session.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie flags: HttpOnly=%v Secure=%v SameSite=%v", session.HttpOnly, session.Secure, session.SameSite)
	}
	if !session.Expires.Equal(apptest.Start.Add(30 * 24 * time.Hour)) {
		t.Errorf("cookie expires %v", session.Expires)
	}
	res := a.Do(t, http.MethodGet, "/api/me", nil, session)
	if res.Code != http.StatusOK {
		t.Fatalf("me: status %d", res.Code)
	}
	var me struct{ Username, Role string }
	if err := json.Unmarshal(res.Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	if me.Username != "admin" || me.Role != "admin" {
		t.Errorf("me = %+v", me)
	}
}

func TestLoginWithWrongPasswordIs401(t *testing.T) {
	a := apptest.New(t)
	a.CreateLocalUser(t, "admin", "s3cret-pass", "admin")

	for _, creds := range [][2]string{{"admin", "wrong"}, {"nobody", "s3cret-pass"}} {
		res := a.Do(t, http.MethodPost, "/api/login", map[string]string{"username": creds[0], "password": creds[1]}, nil)
		if res.Code != http.StatusUnauthorized {
			t.Errorf("login %v: status %d, want 401", creds, res.Code)
		}
		if len(res.Result().Cookies()) != 0 {
			t.Errorf("login %v: set a cookie", creds)
		}
	}
}

func TestSessionStoresOnlyTokenHash(t *testing.T) {
	a := apptest.New(t)
	session := a.LoginAdmin(t)

	var stored []byte
	if err := a.DB.QueryRow("SELECT token_hash FROM sessions").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	want := sha256.Sum256([]byte(session.Value))
	if string(stored) != string(want[:]) {
		t.Errorf("stored token_hash is not SHA-256 of the cookie token")
	}
}

func TestLogoutInvalidatesSessionServerSide(t *testing.T) {
	a := apptest.New(t)
	session := a.LoginAdmin(t)

	res := a.Do(t, http.MethodPost, "/api/logout", struct{}{}, session)
	if res.Code != http.StatusNoContent {
		t.Fatalf("logout: status %d", res.Code)
	}

	// The old cookie value is replayed, as a stolen cookie would be.
	if res := a.Do(t, http.MethodGet, "/api/me", nil, session); res.Code != http.StatusUnauthorized {
		t.Errorf("me after logout: status %d, want 401", res.Code)
	}
}

func TestSessionExpires(t *testing.T) {
	a := apptest.New(t)
	session := a.LoginAdmin(t)

	a.Clock.Advance(30*24*time.Hour - time.Second)
	if res := a.Do(t, http.MethodGet, "/api/me", nil, session); res.Code != http.StatusOK {
		t.Fatalf("me before expiry: status %d", res.Code)
	}
	a.Clock.Advance(time.Second)
	if res := a.Do(t, http.MethodGet, "/api/me", nil, session); res.Code != http.StatusUnauthorized {
		t.Errorf("me at expiry: status %d, want 401", res.Code)
	}
}

func TestMutatingAPIRequiresJSON(t *testing.T) {
	a := apptest.New(t)
	session := a.LoginAdmin(t)

	for _, ct := range []string{"", "text/plain", "application/x-www-form-urlencoded"} {
		res := a.Do(t, http.MethodPost, "/api/logout", nil, session, "Content-Type", ct)
		if res.Code != http.StatusUnsupportedMediaType {
			t.Errorf("Content-Type %q: status %d, want 415", ct, res.Code)
		}
	}
	if res := a.Do(t, http.MethodGet, "/api/me", nil, session); res.Code != http.StatusOK {
		t.Errorf("session was logged out by a rejected request: status %d", res.Code)
	}
}

func TestAPIReadsSupportETag(t *testing.T) {
	a := apptest.New(t)
	session := a.LoginAdmin(t)

	first := a.Do(t, http.MethodGet, "/api/me", nil, session)
	tag := first.Header().Get("ETag")
	if tag == "" {
		t.Fatal("no ETag")
	}

	again := a.Do(t, http.MethodGet, "/api/me", nil, session, "If-None-Match", tag)
	if again.Code != http.StatusNotModified || again.Body.Len() != 0 {
		t.Errorf("If-None-Match current tag: status %d, body %q; want 304, empty", again.Code, again.Body)
	}

	stale := a.Do(t, http.MethodGet, "/api/me", nil, session, "If-None-Match", `"stale"`)
	if stale.Code != http.StatusOK || stale.Body.String() != first.Body.String() {
		t.Errorf("If-None-Match stale tag: status %d", stale.Code)
	}
}

func TestPlaceholderPage(t *testing.T) {
	a := apptest.New(t)

	res := a.Do(t, http.MethodGet, "/", nil, nil)

	if res.Code != http.StatusOK || !strings.Contains(res.Header().Get("Content-Type"), "text/html") {
		t.Errorf("status %d, Content-Type %q", res.Code, res.Header().Get("Content-Type"))
	}
}
