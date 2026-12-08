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
	"sync"
	"testing"
	"time"

	"hyper/internal/app"
	"hyper/internal/auth"
	"hyper/internal/db"
	"hyper/internal/provider"
	"hyper/internal/provider/providertest"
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
}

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
	return &App{
		Handler:  app.New(app.Config{DB: sqlDB, Now: clock.Now, Getenv: func(k string) string { return env[k] }, Providers: []provider.Provider{fake}}),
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
	for _, c := range res.Result().Cookies() {
		if c.Name == auth.CookieName {
			return c
		}
	}
	t.Fatal("login: no session cookie")
	return nil
}

// LoginAdmin creates a local admin and returns its session cookie.
func (a *App) LoginAdmin(t testing.TB) *http.Cookie {
	t.Helper()
	a.CreateLocalUser(t, "admin", "admin-password", "admin")
	return a.Login(t, "admin", "admin-password")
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
