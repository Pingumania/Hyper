package main

import (
	"context"
	"net/http"
	"testing"

	"hyper/internal/apptest"
	"hyper/internal/db"
)

func TestLoadConfig(t *testing.T) {
	env := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}

	c, err := loadConfig(env(map[string]string{"HYPER_PUBLIC_URL": "https://hyper.example.com"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.ListenAddr != ":8080" || c.DataDir != "/data" {
		t.Errorf("defaults = %+v", c)
	}

	for name, m := range map[string]map[string]string{
		"no public URL":          {},
		"relative public URL":    {"HYPER_PUBLIC_URL": "hyper.example.com"},
		"admin without password": {"HYPER_PUBLIC_URL": "https://hyper.example.com", "HYPER_ADMIN_USERNAME": "admin"},
	} {
		if _, err := loadConfig(env(m)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestEnvAdminIsOnlyTheFirstAdmin(t *testing.T) {
	a := apptest.New(t)
	start := func() {
		t.Helper()
		if err := createFirstAdmin(context.Background(), db.New(a.DB), "admin", "env-password"); err != nil {
			t.Fatal(err)
		}
	}
	start()
	session := a.Login(t, "admin", "env-password")
	a.Do(t, http.MethodPut, "/api/me/password", map[string]string{"current": "env-password", "new": "ui-password"}, session)
	a.Do(t, http.MethodPatch, "/api/me", map[string]string{"username": "ada"}, session)

	start()

	a.Login(t, "ada", "ui-password")
	var users int
	if err := a.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&users); err != nil || users != 1 {
		t.Errorf("users after a restart = %d, %v", users, err)
	}
}
