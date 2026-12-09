package app_test

import (
	"net/http"
	"strings"
	"testing"

	"hyper/internal/apptest"
)

func TestSPAServesIndexAtRoot(t *testing.T) {
	a := apptest.New(t)

	res := a.Do(t, http.MethodGet, "/", nil, nil)

	if res.Code != http.StatusOK || !strings.Contains(res.Header().Get("Content-Type"), "text/html") || !strings.Contains(res.Body.String(), "Hyper SPA") {
		t.Fatalf("status %d, Content-Type %q, body %q", res.Code, res.Header().Get("Content-Type"), res.Body.String())
	}
	if got := res.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("Cache-Control %q, want no-cache", got)
	}
}

func TestSPAFallbackServesIndexForClientRoutes(t *testing.T) {
	a := apptest.New(t)

	for _, path := range []string{"/library", "/items/42", "/settings/preferences"} {
		res := a.Do(t, http.MethodGet, path, nil, nil)

		if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "Hyper SPA") {
			t.Errorf("%s: status %d, body %q", path, res.Code, res.Body.String())
		}
		if got := res.Header().Get("Cache-Control"); got != "no-cache" {
			t.Errorf("%s: Cache-Control %q, want no-cache", path, got)
		}
	}
}

func TestSPAHashedAssetsAreImmutable(t *testing.T) {
	a := apptest.New(t)

	res := a.Do(t, http.MethodGet, "/_app/immutable/entry/app.Ab12.js", nil, nil)

	if res.Code != http.StatusOK || res.Body.String() != "console.log('app')" {
		t.Fatalf("status %d, body %q", res.Code, res.Body.String())
	}
	if got := res.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Errorf("Cache-Control %q", got)
	}
}

func TestSPAUnhashedFilesRevalidate(t *testing.T) {
	a := apptest.New(t)

	res := a.Do(t, http.MethodGet, "/service-worker.js", nil, nil)

	if res.Code != http.StatusOK || res.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("status %d, Cache-Control %q", res.Code, res.Header().Get("Cache-Control"))
	}
}

func TestSPAMissingAssetIs404(t *testing.T) {
	a := apptest.New(t)

	res := a.Do(t, http.MethodGet, "/_app/immutable/entry/gone.Zz99.js", nil, nil)

	if res.Code != http.StatusNotFound {
		t.Errorf("status %d, want 404 so a stale chunk never loads HTML", res.Code)
	}
}

func TestSPANeverShadowsServerRoutes(t *testing.T) {
	a := apptest.New(t)

	for _, path := range []string{"/api", "/api/nope", "/feed", "/feed/", "/feed/a/b", "/images", "/images/1", "/images/1/a/b"} {
		res := a.Do(t, http.MethodGet, path, nil, nil)

		if res.Code == http.StatusOK || strings.Contains(res.Body.String(), "Hyper SPA") {
			t.Errorf("%s: status %d, body %q", path, res.Code, res.Body.String())
		}
	}
}

func TestSPARejectsWrites(t *testing.T) {
	a := apptest.New(t)

	res := a.Do(t, http.MethodPost, "/library", struct{}{}, nil)

	if res.Code != http.StatusMethodNotAllowed {
		t.Errorf("status %d, want 405", res.Code)
	}
}
