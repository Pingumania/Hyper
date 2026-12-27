package app_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http"
	"strings"
	"testing"

	"hyper/internal/apptest"
)

type profile struct {
	Username      string `json:"username"`
	HasPassword   bool   `json:"hasPassword"`
	NeedsPassword bool   `json:"needsPassword"`
	Picture       string `json:"picture"`
}

func getProfile(t *testing.T, a *apptest.App, session *http.Cookie) profile {
	t.Helper()
	res := a.Do(t, http.MethodGet, "/api/me", nil, session)
	var p profile
	if err := json.Unmarshal(res.Body.Bytes(), &p); err != nil {
		t.Fatalf("me: status %d: %v", res.Code, err)
	}
	return p
}

func TestChangeUsername(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)
	a.CreateLocalUser(t, "bob", "bob-password", "user")

	for name, want := range map[string]int{"bob": http.StatusConflict, "  ": http.StatusBadRequest, "a\nb": http.StatusBadRequest, strings.Repeat("x", 65): http.StatusBadRequest} {
		if res := a.Do(t, http.MethodPatch, "/api/me", map[string]string{"username": name}, admin); res.Code != want {
			t.Errorf("username %q: status %d, want %d: %s", name, res.Code, want, res.Body)
		}
	}
	if res := a.Do(t, http.MethodPatch, "/api/me", map[string]string{"username": " Zoë "}, admin); res.Code != http.StatusOK {
		t.Fatalf("status %d: %s", res.Code, res.Body)
	}
	if got := getProfile(t, a, admin).Username; got != "Zoë" {
		t.Errorf("username = %q", got)
	}
	a.Login(t, "Zoë", "admin-password")
}

func TestChangePassword(t *testing.T) {
	a := apptest.New(t)
	other := a.LoginAdmin(t)
	session := a.Login(t, "admin", "admin-password")

	for body, want := range map[[2]string]int{
		{"wrong", "new-password"}:   http.StatusForbidden,
		{"", "new-password"}:        http.StatusForbidden,
		{"admin-password", "short"}: http.StatusBadRequest,
	} {
		if res := a.Do(t, http.MethodPut, "/api/me/password", map[string]string{"current": body[0], "new": body[1]}, session); res.Code != want {
			t.Errorf("%q: status %d, want %d: %s", body, res.Code, want, res.Body)
		}
	}
	if res := a.Do(t, http.MethodGet, "/api/me", nil, other); res.Code != http.StatusOK {
		t.Fatalf("a refused change ended the other session: status %d", res.Code)
	}

	if res := a.Do(t, http.MethodPut, "/api/me/password", map[string]string{"current": "admin-password", "new": "newpass8"}, session); res.Code != http.StatusNoContent {
		t.Fatalf("status %d: %s", res.Code, res.Body)
	}
	if res := a.Do(t, http.MethodGet, "/api/me", nil, session); res.Code != http.StatusOK {
		t.Errorf("own session ended: status %d", res.Code)
	}
	if res := a.Do(t, http.MethodGet, "/api/me", nil, other); res.Code != http.StatusUnauthorized {
		t.Errorf("other session still works: status %d", res.Code)
	}
	if res := a.Do(t, http.MethodPost, "/api/login", map[string]string{"username": "admin", "password": "admin-password"}, nil); res.Code != http.StatusUnauthorized {
		t.Errorf("old password still works: status %d", res.Code)
	}
	a.Login(t, "admin", "newpass8")
}

func TestOIDCUserSetsAFirstPassword(t *testing.T) {
	a := apptest.New(t)
	iss := apptest.NewIssuer(t, a.Clock.Now)
	a.UseIssuer(iss)
	claims := map[string]any{"sub": "s1", "preferred_username": "ada"}
	session := apptest.SessionCookie(a.OIDCLogin(t, iss, claims))
	if p := getProfile(t, a, session); p.HasPassword || p.NeedsPassword {
		t.Fatalf("profile = %+v", p)
	}

	if res := a.Do(t, http.MethodPut, "/api/me/password", map[string]string{"new": "ada-password"}, session); res.Code != http.StatusNoContent {
		t.Fatalf("status %d: %s", res.Code, res.Body)
	}
	if p := getProfile(t, a, session); !p.HasPassword || !p.NeedsPassword {
		t.Errorf("profile = %+v", p)
	}
	a.Login(t, "ada", "ada-password")

	if res := a.Do(t, http.MethodPatch, "/api/me", map[string]string{"username": "ada2"}, session); res.Code != http.StatusOK {
		t.Fatalf("rename: status %d: %s", res.Code, res.Body)
	}
	if p := getProfile(t, a, apptest.SessionCookie(a.OIDCLogin(t, iss, claims))); p.Username != "ada2" {
		t.Errorf("OIDC login after the rename gives %+v", p)
	}
}

func jpegOf(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h)), nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestPicture(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)
	put := func(data []byte) int {
		return a.Do(t, http.MethodPut, "/api/me/picture", map[string][]byte{"jpeg": data}, admin).Code
	}
	if got := getProfile(t, a, admin).Picture; got != "" {
		t.Fatalf("picture before the upload = %q", got)
	}

	for name, data := range map[string][]byte{
		"none": nil, "not an image": []byte("<script>alert(1)</script>"), "not square": jpegOf(t, 64, 32),
		"too large": jpegOf(t, 1025, 1025), "cut off": jpegOf(t, 64, 64)[:300], "too many bytes": make([]byte, 1<<20),
	} {
		if code := put(data); code != http.StatusBadRequest {
			t.Errorf("%s: status %d", name, code)
		}
	}

	want := jpegOf(t, 64, 64)
	if code := put(want); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	first := getProfile(t, a, admin).Picture
	res := a.Do(t, http.MethodGet, first, nil, admin)
	if res.Code != http.StatusOK || res.Header().Get("Content-Type") != "image/jpeg" || !bytes.Equal(res.Body.Bytes(), want) {
		t.Fatalf("picture %q: status %d, type %q, %d bytes", first, res.Code, res.Header().Get("Content-Type"), res.Body.Len())
	}
	if put(want); getProfile(t, a, admin).Picture == first {
		t.Error("the URL stayed the same after a new upload")
	}

	a.CreateLocalUser(t, "bob", "bob-password", "user")
	bob := a.Login(t, "bob", "bob-password")
	if res := a.Do(t, http.MethodGet, first, nil, bob); res.Code != http.StatusNotFound {
		t.Errorf("bob gets the admin's picture: status %d", res.Code)
	}

	if res := a.Do(t, http.MethodDelete, "/api/me/picture", map[string]string{}, admin); res.Code != http.StatusOK {
		t.Fatalf("delete: status %d: %s", res.Code, res.Body)
	}
	if got := getProfile(t, a, admin).Picture; got != "" {
		t.Errorf("picture after the delete = %q", got)
	}
}
