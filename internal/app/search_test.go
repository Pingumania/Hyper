package app_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"hyper/internal/apptest"
	"hyper/internal/httpapi"
	"hyper/internal/provider"
)

func searchNames(t *testing.T, a *apptest.App, c *http.Cookie, query string) string {
	t.Helper()
	out := []string{}
	for _, it := range decode[[]httpapi.ItemSummary](t, a.Do(t, "GET", "/api/search?"+query, nil, c)) {
		out = append(out, it.Name)
	}
	return fmt.Sprint(out)
}

func TestLibrarySearchFindsAnyStoredNameWithoutProvider(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	spirited := provider.Item{ProviderID: "movie/129", MediaType: provider.Movie, Name: "Spirited Away", OriginalName: "千と千尋の神隠し", OriginalLang: "ja", Precision: provider.TBA}
	track(t, a, c, "/api/library", spirited, dated("movie/1", "Amélie", provider.Movie, "", provider.TBA))
	a.Provider.SetErr(fmt.Errorf("provider down"))

	for q, want := range map[string]string{
		"spirit":    "[Spirited Away]",
		"千と千尋の神隠し":  "[Spirited Away]",
		"amelie":    "[Amélie]",
		"away":      "[Spirited Away]",
		"nothing":   "[]",
		"-":         "[]",
		"%22away":   "[Spirited Away]",
		"away%20sp": "[Spirited Away]",
	} {
		if got := searchNames(t, a, c, "scope=library&q="+q); got != want {
			t.Errorf("%s: got %s, want %s", q, got, want)
		}
	}
}

func TestSearchRanksLibraryThenExactThenPrefixThenPopularity(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	popular := func(pid, name string, popularity float64) provider.Item {
		it := dated(pid, name, provider.Movie, "", provider.TBA)
		it.Popularity = popularity
		return it
	}
	track(t, a, c, "/api/library", popular("movie/1", "The Dune Saga", 1))
	a.Provider.Add(popular("movie/2", "Dune", 2), popular("movie/3", "Dune: Part Two", 3), popular("movie/4", "Children of Dune", 5), popular("movie/5", "Messiah of Dune", 4))
	search(t, a, c, "dune")

	if got, want := searchNames(t, a, c, "q=dune"), "[The Dune Saga Dune Dune: Part Two Children of Dune Messiah of Dune]"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestExactMatchIgnoresNonASCIICase(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	vital := dated("movie/1", "Élan Vital", provider.Movie, "", provider.TBA)
	vital.Popularity = 5
	a.Provider.Add(vital, dated("movie/2", "Élan", provider.Movie, "", provider.TBA))
	search(t, a, c, "lan")

	if got, want := searchNames(t, a, c, "local=1&q=%C3%A9lan"), "[Élan Élan Vital]"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEverywhereAppendsProviderResultsAndFiltersMediaType(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	track(t, a, c, "/api/library", dated("movie/1", "Halo Legends", provider.Movie, "", provider.TBA))
	a.Provider.Add(dated("2", "Halo Infinite", provider.Game, "", provider.TBA), dated("3", "Halo 3", provider.Game, "", provider.TBA))

	if got, want := searchNames(t, a, c, "q=halo"), "[Halo Legends Halo Infinite Halo 3]"; got != want {
		t.Errorf("everywhere: got %s, want %s", got, want)
	}
	if got, want := searchNames(t, a, c, "q=halo&type=game"), "[Halo Infinite Halo 3]"; got != want {
		t.Errorf("games: got %s, want %s", got, want)
	}
	if got, want := searchNames(t, a, c, "q=halo&type=movie&scope=library"), "[Halo Legends]"; got != want {
		t.Errorf("library movies: got %s, want %s", got, want)
	}
	if res := a.Do(t, "GET", "/api/search?q=halo&type=anime", nil, c); res.Code != http.StatusBadRequest {
		t.Errorf("bad type: status %d", res.Code)
	}
}

func TestLocalEverywhereSearchSkipsProviders(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	a.Provider.Add(dated("movie/1", "Halo Legends", provider.Movie, "", provider.TBA))
	search(t, a, c, "halo")
	a.Provider.Add(dated("2", "Halo Infinite", provider.Game, "", provider.TBA))
	a.Provider.SetErr(fmt.Errorf("provider down"))

	if got, want := searchNames(t, a, c, "q=halo&local=1"), "[Halo Legends]"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEverywhereSearchKeepsLocalResultsWhenProvidersFail(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	a.Provider.Add(dated("movie/1", "Halo Legends", provider.Movie, "", provider.TBA))
	search(t, a, c, "halo")
	a.Provider.SetErr(fmt.Errorf("provider down"))

	if got, want := searchNames(t, a, c, "q=halo"), "[Halo Legends]"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if res := a.Do(t, "GET", "/api/search?q=nothing", nil, c); res.Code != http.StatusBadGateway {
		t.Errorf("no local results: status %d", res.Code)
	}
}

func TestCollectionSearchSearchesOnlyThatCollection(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	col := newCollection(t, a, c, "Sci-fi")
	track(t, a, c, col+"/items", dated("movie/1", "Alien", provider.Movie, "", provider.TBA))
	track(t, a, c, "/api/library", dated("movie/2", "Aliens", provider.Movie, "", provider.TBA))
	cid := strings.TrimPrefix(col, "/api/collections/")

	if got := searchNames(t, a, c, "q=alien&scope=collection&collection="+cid); got != "[Alien]" {
		t.Errorf("own: got %s", got)
	}
	a.CreateLocalUser(t, "bob", "bob-password", "user")
	bob := a.Login(t, "bob", "bob-password")
	if got := searchNames(t, a, bob, "q=alien&scope=collection&collection="+cid); got != "[]" {
		t.Errorf("bob: got %s", got)
	}
	if res := a.Do(t, "GET", "/api/search?q=alien&scope=collection", nil, c); res.Code != http.StatusBadRequest {
		t.Errorf("no collection: status %d", res.Code)
	}
}

func TestSearchShowsNamesInLanguage(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	spirited := dated("movie/129", "Spirited Away", provider.Movie, "", provider.TBA)
	track(t, a, c, "/api/library", spirited)
	if res := a.Do(t, "PATCH", "/api/settings", map[string]string{"default_language": "de"}, c); res.Code != http.StatusOK {
		t.Fatalf("settings: status %d", res.Code)
	}
	spirited.Name = "Chihiros Reise ins Zauberland"
	a.Provider.Add(spirited)
	id := searchID(t, a, c, "q=spirited&scope=library")
	if res := a.Do(t, "POST", fmt.Sprintf("/api/items/%d/refresh", id), struct{}{}, c); res.Code != http.StatusNoContent {
		t.Fatalf("refresh: status %d", res.Code)
	}

	for _, q := range []string{"spirited", "chihiro"} {
		if got := searchNames(t, a, c, "scope=library&q="+q); got != "[Chihiros Reise ins Zauberland]" {
			t.Errorf("%s: got %s", q, got)
		}
	}

	spirited.Name = "Chihiros Reise"
	a.Provider.Add(spirited)
	if res := a.Do(t, "POST", fmt.Sprintf("/api/items/%d/refresh", id), struct{}{}, c); res.Code != http.StatusNoContent {
		t.Fatalf("refresh: status %d", res.Code)
	}
	if got := searchNames(t, a, c, "scope=library&q=zauberland"); got != "[]" {
		t.Errorf("renamed Item still found by old name: %s", got)
	}
}

func searchID(t *testing.T, a *apptest.App, c *http.Cookie, query string) int64 {
	t.Helper()
	return decode[[]httpapi.ItemSummary](t, a.Do(t, "GET", "/api/search?"+query, nil, c))[0].ID
}
