package app_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"hyper/internal/apptest"
)

type user struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Disabled bool   `json:"disabled"`
}

func listUsers(t *testing.T, a *apptest.App, session *http.Cookie) map[string]user {
	t.Helper()
	res := a.Do(t, http.MethodGet, "/api/users", nil, session)
	if res.Code != http.StatusOK {
		t.Fatalf("list users: status %d: %s", res.Code, res.Body)
	}
	var page struct {
		Items []user `json:"items"`
		Total int64  `json:"total"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if page.Total != int64(len(page.Items)) {
		t.Fatalf("total %d, items %d", page.Total, len(page.Items))
	}
	m := map[string]user{}
	for _, u := range page.Items {
		m[u.Username] = u
	}
	return m
}

func TestListUsers(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)
	a.CreateLocalUser(t, "bob", "bob-password", "user")

	got := listUsers(t, a, admin)

	if len(got) != 2 || got["admin"].Role != "admin" || got["bob"].Role != "user" || got["bob"].Disabled || got["bob"].ID == 0 {
		t.Fatalf("users = %+v", got)
	}
}

func patchUser(t *testing.T, a *apptest.App, session *http.Cookie, id int64, body any, want int) user {
	t.Helper()
	res := a.Do(t, http.MethodPatch, fmt.Sprintf("/api/users/%d", id), body, session)
	if res.Code != want {
		t.Fatalf("patch user %d: status %d, want %d: %s", id, res.Code, want, res.Body)
	}
	var u user
	if want == http.StatusOK {
		if err := json.Unmarshal(res.Body.Bytes(), &u); err != nil {
			t.Fatal(err)
		}
	}
	return u
}

func TestChangeRole(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)
	a.CreateLocalUser(t, "bob", "bob-password", "user")
	bob := listUsers(t, a, admin)["bob"]

	got := patchUser(t, a, admin, bob.ID, map[string]any{"role": "admin"}, http.StatusOK)

	if got.Role != "admin" || got.Disabled || listUsers(t, a, admin)["bob"].Role != "admin" {
		t.Fatalf("bob = %+v", got)
	}
	patchUser(t, a, admin, bob.ID, map[string]any{"role": "owner"}, http.StatusBadRequest)
	patchUser(t, a, admin, bob.ID, map[string]any{"rol": "user"}, http.StatusBadRequest)
	patchUser(t, a, admin, 9999, map[string]any{"role": "user"}, http.StatusNotFound)
}

func TestDisableUser(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)
	a.CreateLocalUser(t, "bob", "bob-password", "user")
	session := a.Login(t, "bob", "bob-password")
	bob := listUsers(t, a, admin)["bob"]

	got := patchUser(t, a, admin, bob.ID, map[string]any{"disabled": true}, http.StatusOK)

	if !got.Disabled || got.Role != "user" {
		t.Fatalf("bob = %+v", got)
	}
	if res := a.Do(t, http.MethodGet, "/api/me", nil, session); res.Code != http.StatusUnauthorized {
		t.Fatalf("session of disabled user: status %d", res.Code)
	}
	var n int
	if err := a.DB.QueryRow("SELECT COUNT(*) FROM sessions WHERE user_id = ?", bob.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("sessions left: %d, %v", n, err)
	}
	if res := a.Do(t, http.MethodPost, "/api/login", map[string]string{"username": "bob", "password": "bob-password"}, nil); res.Code != http.StatusForbidden {
		t.Fatalf("login of disabled user: status %d", res.Code)
	}

	patchUser(t, a, admin, bob.ID, map[string]any{"disabled": false}, http.StatusOK)

	a.Login(t, "bob", "bob-password")
}

func TestLastAdminIsKept(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)
	a.CreateLocalUser(t, "bob", "bob-password", "user")
	users := listUsers(t, a, admin)
	self, bob := users["admin"].ID, users["bob"].ID

	patchUser(t, a, admin, self, map[string]any{"role": "user"}, http.StatusConflict)
	patchUser(t, a, admin, self, map[string]any{"disabled": true}, http.StatusConflict)
	if res := a.Do(t, http.MethodDelete, fmt.Sprintf("/api/users/%d", self), struct{}{}, admin); res.Code != http.StatusConflict {
		t.Fatalf("delete last admin: status %d", res.Code)
	}

	patchUser(t, a, admin, bob, map[string]any{"role": "admin", "disabled": true}, http.StatusOK)
	patchUser(t, a, admin, self, map[string]any{"role": "user"}, http.StatusConflict)

	patchUser(t, a, admin, bob, map[string]any{"disabled": false}, http.StatusOK)
	patchUser(t, a, admin, self, map[string]any{"role": "user"}, http.StatusOK)
}

func TestDeleteUser(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)
	a.CreateLocalUser(t, "bob", "bob-password", "user")
	session := a.Login(t, "bob", "bob-password")
	trackAll(t, a, session, dune)
	if res := a.Do(t, http.MethodPost, "/api/collections", map[string]string{"name": "Sci-fi"}, session); res.Code != http.StatusOK && res.Code != http.StatusCreated {
		t.Fatalf("create collection: status %d", res.Code)
	}
	feed := newFeed(t, a, session)
	bob := listUsers(t, a, admin)["bob"]

	if res := a.Do(t, http.MethodDelete, fmt.Sprintf("/api/users/%d", bob.ID), struct{}{}, admin); res.Code != http.StatusNoContent {
		t.Fatalf("delete: status %d: %s", res.Code, res.Body)
	}

	if _, ok := listUsers(t, a, admin)["bob"]; ok {
		t.Fatal("bob still listed")
	}
	if res := a.Do(t, http.MethodGet, feed, nil, nil); res.Code != http.StatusNotFound {
		t.Fatalf("feed of deleted user: status %d", res.Code)
	}
	if res := a.Do(t, http.MethodGet, "/api/me", nil, session); res.Code != http.StatusUnauthorized {
		t.Fatalf("session of deleted user: status %d", res.Code)
	}
	for _, table := range []string{"library_items", "collections", "sessions"} {
		var n int
		if err := a.DB.QueryRow("SELECT COUNT(*) FROM "+table+" WHERE user_id = ?", bob.ID).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s left: %d, %v", table, n, err)
		}
	}
	if res := a.Do(t, http.MethodDelete, fmt.Sprintf("/api/users/%d", bob.ID), struct{}{}, admin); res.Code != http.StatusNotFound {
		t.Fatalf("delete again: status %d", res.Code)
	}
}

func TestUserManagementIsAdminOnly(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)
	a.CreateLocalUser(t, "bob", "bob-password", "user")
	session := a.Login(t, "bob", "bob-password")
	path := fmt.Sprintf("/api/users/%d", listUsers(t, a, admin)["admin"].ID)

	for _, req := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/api/users", nil},
		{http.MethodPatch, path, map[string]any{"role": "user"}},
		{http.MethodDelete, path, struct{}{}},
	} {
		if res := a.Do(t, req.method, req.path, req.body, session); res.Code != http.StatusForbidden {
			t.Errorf("%s %s as user: status %d", req.method, req.path, res.Code)
		}
	}
}
