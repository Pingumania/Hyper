package app_test

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"

	"hyper/internal/apptest"
	"hyper/internal/httpapi"
	"hyper/internal/provider"
)

var matrixDE = provider.Item{Name: "Matrix", Summary: "Ein Hacker erfährt die Wahrheit.", Tagline: "Glaube das Unglaubliche.", Genres: []string{"Action", "Science-Fiction"}}

func language(t *testing.T, a *apptest.App, c *http.Cookie) string {
	t.Helper()
	_, m := me(t, a, c)
	return m.Language
}

func setLanguage(t *testing.T, a *apptest.App, c *http.Cookie, lang string) {
	t.Helper()
	if got := decode[httpapi.Me](t, a.Do(t, "PATCH", "/api/me", map[string]string{"language": lang}, c)); got.Language != lang {
		t.Fatalf("me %+v", got)
	}
}

// german logs in a user whose Language is de.
func german(t *testing.T, a *apptest.App) *http.Cookie {
	t.Helper()
	a.CreateLocalUser(t, "anna", "anna-password", "user")
	c := a.Login(t, "anna", "anna-password")
	setLanguage(t, a, c, "de")
	return c
}

// trackMatrix finds the Matrix through search and tracks it.
func trackMatrix(t *testing.T, a *apptest.App, c *http.Cookie) int64 {
	t.Helper()
	a.Provider.Add(matrix)
	found := search(t, a, c, "matrix")
	if len(found) != 1 {
		t.Fatalf("search %+v", found)
	}
	if res := a.Do(t, "PUT", fmt.Sprintf("/api/library/%d", found[0].ID), struct{}{}, c); res.Code != http.StatusNoContent {
		t.Fatalf("track: status %d: %s", res.Code, res.Body)
	}
	return found[0].ID
}

// syncDue moves past the monthly tier of a Released movie, shortened to stay within the session TTL, and runs the worker.
func syncDue(t *testing.T, a *apptest.App) {
	t.Helper()
	a.Env["HYPER_SYNC_MONTHLY_INTERVAL"] = "24h"
	a.Clock.Advance(25 * time.Hour)
	runWorker(t, a)
}

func TestLanguageDefaultsToInstanceAndUserOverrides(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)
	if got := language(t, a, admin); got != "en" {
		t.Fatalf("default language %q", got)
	}
	a.Env["HYPER_DEFAULT_LANGUAGE"] = "fr"
	if got := language(t, a, admin); got != "fr" {
		t.Fatalf("instance language %q", got)
	}
	anna := german(t, a)
	if got := language(t, a, anna); got != "de" {
		t.Fatalf("override %q", got)
	}
	if res := a.Do(t, "PATCH", "/api/me", map[string]string{"language": "German"}, anna); res.Code != http.StatusBadRequest {
		t.Fatalf("invalid language: status %d", res.Code)
	}
}

func TestItemTextFollowsUserLanguage(t *testing.T) {
	a := apptest.New(t)
	a.Provider.Translate(matrix.ProviderID, "de", matrixDE)
	admin := a.LoginAdmin(t)
	anna := german(t, a)

	// Search asks the provider in the user's Language.
	a.Provider.Add(matrix)
	if found := search(t, a, anna, "matrix"); found[0].Name != "Matrix" {
		t.Fatalf("search %+v", found)
	}
	id := trackMatrix(t, a, anna)
	if n := a.Provider.Fetches(matrix.ProviderID); n != 2 {
		t.Fatalf("fetches = %d, want one per Language in use", n)
	}

	de := detail(t, a, anna, id)
	if de.Name != "Matrix" || de.Summary != matrixDE.Summary || de.Tagline != matrixDE.Tagline || string(de.Genres) != `["Action","Science-Fiction"]` {
		t.Fatalf("de detail %+v", de)
	}
	en := detail(t, a, admin, id)
	if en.Name != "The Matrix" || en.Summary != matrix.Summary || string(en.Genres) != `["Action","Science Fiction"]` {
		t.Fatalf("en detail %+v", en)
	}
	if !reflect.DeepEqual(de.Details, en.Details) || len(de.Releases) != len(en.Releases) || de.PrimaryReleaseDate != en.PrimaryReleaseDate {
		t.Fatalf("language-neutral data differs: %+v vs %+v", de, en)
	}
	if got := names(items(t, a, anna, "/api/library")); got != "[Matrix]" {
		t.Fatalf("library %s", got)
	}
	if es := decode[[]httpapi.CalendarEntry](t, a.Do(t, "GET", "/api/calendar/year?year=1999", nil, anna)); len(es) == 0 || es[0].Name != "Matrix" {
		t.Fatalf("calendar %+v", es)
	}
}

func TestUntranslatedProviderIsFetchedOnce(t *testing.T) {
	a := apptest.New(t)
	a.Provider.SetUntranslated()
	anna := german(t, a)
	id := trackMatrix(t, a, anna)
	if n := a.Provider.Fetches(matrix.ProviderID); n != 1 {
		t.Fatalf("fetches = %d, want 1", n)
	}
	if d := detail(t, a, anna, id); d.Name != "The Matrix" || d.Summary != matrix.Summary {
		t.Fatalf("detail %+v", d)
	}
}

func TestMissingTextFallsBackAndIsRetriedAtNextSync(t *testing.T) {
	a := apptest.New(t)
	a.Provider.Translate(matrix.ProviderID, "de", provider.Item{Name: "Matrix"})
	anna := german(t, a)
	id := trackMatrix(t, a, anna)

	d := detail(t, a, anna, id)
	if d.Name != "Matrix" || d.Summary != matrix.Summary || d.Tagline != matrix.Tagline || string(d.Genres) != `["Action","Science Fiction"]` {
		t.Fatalf("instance Language fallback %+v", d)
	}

	a.Provider.Translate(matrix.ProviderID, "de", provider.Item{})
	a.Provider.Translate(matrix.ProviderID, "en", provider.Item{})
	if res := a.Do(t, "POST", fmt.Sprintf("/api/items/%d/refresh", id), struct{}{}, a.LoginAdmin(t)); res.Code != http.StatusNoContent {
		t.Fatalf("refresh: status %d", res.Code)
	}
	if d := detail(t, a, anna, id); d.Name != matrix.OriginalName || d.Summary != "" {
		t.Fatalf("original language fallback %+v", d)
	}

	a.Provider.Translate(matrix.ProviderID, "de", matrixDE)
	syncDue(t, a)
	if d := detail(t, a, anna, id); d.Summary != matrixDE.Summary {
		t.Fatalf("not retried at next sync: %+v", d)
	}
}

func TestOnlyLanguagesInUseAreSynced(t *testing.T) {
	a := apptest.New(t)
	a.Provider.Translate(matrix.ProviderID, "de", matrixDE)
	anna := german(t, a)
	id := trackMatrix(t, a, anna)

	setLanguage(t, a, anna, "fr")
	before := a.Provider.Fetches(matrix.ProviderID)
	syncDue(t, a)
	if n := a.Provider.Fetches(matrix.ProviderID) - before; n != 2 {
		t.Fatalf("sync fetches = %d, want en and fr", n)
	}

	// de is no longer in use, so its text is gone: switching back shows the instance Language until the next sync.
	setLanguage(t, a, anna, "de")
	if d := detail(t, a, anna, id); d.Name != "The Matrix" {
		t.Fatalf("unused Language kept: %+v", d)
	}
}

func TestLocalSearchFallsBackToInstanceLanguageName(t *testing.T) {
	a := apptest.New(t)
	anna := german(t, a)
	id := trackMatrix(t, a, anna)
	a.Provider.Translate(matrix.ProviderID, "de", provider.Item{Summary: matrixDE.Summary})
	if res := a.Do(t, "POST", fmt.Sprintf("/api/items/%d/refresh", id), struct{}{}, a.LoginAdmin(t)); res.Code != http.StatusNoContent {
		t.Fatalf("refresh: status %d", res.Code)
	}

	if got := searchNames(t, a, anna, "scope=library&q=matrix"); got != "[The Matrix]" {
		t.Fatalf("got %s, want the instance Language name", got)
	}
}
