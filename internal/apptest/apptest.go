// Package apptest builds the whole Hyper app on a temp-file SQLite for tests.
package apptest

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"hyper/internal/app"
	"hyper/internal/auth"
	"hyper/internal/db"
	"hyper/internal/provider"
	"hyper/internal/provider/providertest"
	"hyper/internal/syncer"
)

// Start is the time every test clock begins at.
var Start = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

// Clock is a settable time source passed to the app as its now function.
type Clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *Clock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = t
}

func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

type App struct {
	Handler http.Handler
	DB      *sql.DB
	Clock   *Clock
	DataDir string
	// Env is the app's environment; tests set entries to pin settings.
	Env map[string]string
	// Provider is the app's only provider.
	Provider *providertest.Fake
	// Worker is the sync worker; tests call RunOnce instead of starting it.
	Worker *syncer.Syncer
}

// SPA is the built front end every test app serves: an index page, one hashed asset and the service worker.
var SPA = fstest.MapFS{
	"index.html":                       {Data: []byte("<!doctype html><title>Hyper SPA</title>")},
	"_app/immutable/entry/app.Ab12.js": {Data: []byte("console.log('app')")},
	"service-worker.js":                {Data: []byte("self.addEventListener('fetch', () => {})")},
}

// PublicURL is the public base URL every test app runs at.
const PublicURL = "https://hyper.test"

// New opens a fresh migrated database in a temp dir and builds the app on it.
func New(t testing.TB) *App {
	t.Helper()
	dir := t.TempDir()
	clock := &Clock{t: Start}
	sqlDB, err := db.Open(filepath.Join(dir, "hyper.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	if err := db.Migrate(context.Background(), sqlDB, db.Migrations, filepath.Join(dir, "backups"), clock.Now()); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{}
	fake := &providertest.Fake{}
	cfg := app.Config{DB: sqlDB, Now: clock.Now, PublicURL: PublicURL, Getenv: func(k string) string { return env[k] }, Providers: []provider.Provider{fake}, DataDir: dir, SPA: SPA}
	return &App{
		Handler:  app.New(cfg),
		Worker:   app.NewWorker(cfg),
		Provider: fake,
		DB:       sqlDB,
		Clock:    clock,
		DataDir:  dir,
		Env:      env,
	}
}

// CreateLocalUser adds a local-login user the same way the admin bootstrap does.
func (a *App) CreateLocalUser(t testing.TB, username, password, role string) {
	t.Helper()
	if err := auth.EnsureLocalUser(context.Background(), db.New(a.DB), username, password, role); err != nil {
		t.Fatal(err)
	}
}

// Login logs in through the API and returns the session cookie.
func (a *App) Login(t testing.TB, username, password string) *http.Cookie {
	t.Helper()
	res := a.Do(t, http.MethodPost, "/api/login", map[string]string{"username": username, "password": password}, nil)
	if res.Code != http.StatusNoContent {
		t.Fatalf("login: status %d: %s", res.Code, res.Body)
	}
	c := SessionCookie(res)
	if c == nil {
		t.Fatal("login: no session cookie")
	}
	return c
}

// LoginAdmin creates a local admin and returns its session cookie.
func (a *App) LoginAdmin(t testing.TB) *http.Cookie {
	t.Helper()
	a.CreateLocalUser(t, "admin", "admin-password", "admin")
	return a.Login(t, "admin", "admin-password")
}

// UseIssuer pins the app's OIDC settings to iss through env.
func (a *App) UseIssuer(iss *Issuer) {
	a.Env["HYPER_OIDC_ISSUER"] = iss.URL
	a.Env["HYPER_OIDC_CLIENT_ID"] = iss.ClientID
	a.Env["HYPER_OIDC_CLIENT_SECRET"] = iss.ClientSecret
}

// OIDCLogin runs the browser side of an OIDC login with the given ID token claims and returns the callback response.
func (a *App) OIDCLogin(t testing.TB, iss *Issuer, claims map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	res := a.Do(t, http.MethodGet, "/api/auth/oidc/login", nil, nil)
	if res.Code != http.StatusFound {
		t.Fatalf("oidc login: status %d: %s", res.Code, res.Body)
	}
	return a.Callback(t, iss, res.Header().Get("Location"), res.Result().Cookies(), claims, nil)
}

// Callback approves authURL at iss and sends the resulting callback to the app with the given cookies.
func (a *App) Callback(t testing.TB, iss *Issuer, authURL string, cookies []*http.Cookie, claims map[string]any, session *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	cb := iss.Authorize(t, authURL, claims)
	path, ok := strings.CutPrefix(cb, PublicURL)
	if !ok {
		t.Fatalf("redirect_uri %q is not under %s", cb, PublicURL)
	}
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	if session != nil {
		req.AddCookie(session)
	}
	res := httptest.NewRecorder()
	a.Handler.ServeHTTP(res, req)
	return res
}

// SessionCookie returns the session cookie res sets, or nil.
func SessionCookie(res *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range res.Result().Cookies() {
		if c.Name == auth.CookieName && c.MaxAge >= 0 {
			return c
		}
	}
	return nil
}

// Do sends a request to the app. A non-nil body is sent as JSON.
func (a *App) Do(t testing.TB, method, path string, body any, session *http.Cookie, headers ...string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	if session != nil {
		req.AddCookie(session)
	}
	res := httptest.NewRecorder()
	a.Handler.ServeHTTP(res, req)
	return res
}
