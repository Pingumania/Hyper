package app_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"hyper/internal/apptest"
	"hyper/internal/httpapi"
	"hyper/internal/provider"
)

var matrix = provider.Item{
	ProviderID: "movie/603", MediaType: provider.Movie, Name: "The Matrix", OriginalName: "The Matrix", OriginalLang: "en",
	Summary: "A hacker learns the truth.", Tagline: "Believe the unbelievable.", Cover: "https://img.example/matrix.jpg",
	Date: "1999-03-31", Precision: provider.Day,
	Releases: []provider.Release{
		{Country: "US", ReleaseType: provider.Theatrical, Date: "1999-03-31", Precision: provider.Day},
		{Country: "US", ReleaseType: provider.Physical, Date: "1999-09-21", Precision: provider.Day},
		{Country: "DE", ReleaseType: provider.Theatrical, Date: "1999-06-17", Precision: provider.Day},
		{Country: "AU", ReleaseType: provider.Theatrical, Date: "1999-03-25", Precision: provider.Day},
	},
	Genres:  []string{"Action", "Science Fiction"},
	Details: provider.Details{Runtime: 136},
}

var undated = provider.Item{
	ProviderID: "movie/999", MediaType: provider.Movie, Name: "The Matrix 5", OriginalName: "The Matrix 5", OriginalLang: "en", Precision: provider.TBA,
}

func decode[T any](t *testing.T, res *httptest.ResponseRecorder) T {
	t.Helper()
	if res.Code != http.StatusOK {
		t.Fatalf("status %d: %s", res.Code, res.Body)
	}
	var v T
	if err := json.Unmarshal(res.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func search(t *testing.T, a *apptest.App, c *http.Cookie, q string) []httpapi.ItemSummary {
	t.Helper()
	return decode[[]httpapi.ItemSummary](t, a.Do(t, "GET", "/api/search?q="+q, nil, c))
}

func TestSearchStoresShallowItems(t *testing.T) {
	a := apptest.New(t)
	a.Provider.Add(matrix, undated)
	c := a.LoginAdmin(t)

	got := search(t, a, c, "matrix")
	if len(got) != 2 {
		t.Fatalf("got %+v", got)
	}
	m := got[0]
	if m.Name != "The Matrix" || m.MediaType != "movie" || !strings.HasPrefix(m.Cover, fmt.Sprintf("/images/%d/", m.ID)) || m.PrimaryReleaseDate != "1999-03-31" || m.PrimaryReleasePrecision != "day" || m.Tracked {
		t.Fatalf("summary %+v", m)
	}
	if got[1].PrimaryReleaseDate != "" || got[1].PrimaryReleasePrecision != "tba" {
		t.Fatalf("undated %+v", got[1])
	}
	if n := a.Provider.Fetches("movie/603"); n != 0 {
		t.Fatalf("search fetched in full %d times", n)
	}
	if again := search(t, a, c, "matrix"); again[0].ID != m.ID {
		t.Fatalf("repeated search made a new Item: %d vs %d", again[0].ID, m.ID)
	}
}

func TestSearchNeedsQuery(t *testing.T) {
	a := apptest.New(t)
	if res := a.Do(t, "GET", "/api/search?q=", nil, a.LoginAdmin(t)); res.Code != http.StatusBadRequest {
		t.Fatalf("status %d", res.Code)
	}
}

func TestSearchProviderDown(t *testing.T) {
	a := apptest.New(t)
	a.Provider.SetErr(errors.New("boom"))
	if res := a.Do(t, "GET", "/api/search?q=matrix", nil, a.LoginAdmin(t)); res.Code != http.StatusBadGateway {
		t.Fatalf("status %d", res.Code)
	}
}

func TestOpenFetchesOnceAndShowsReleases(t *testing.T) {
	a := apptest.New(t)
	a.Provider.Add(matrix)
	c := a.LoginAdmin(t)
	id := search(t, a, c, "matrix")[0].ID
	path := fmt.Sprintf("/api/items/%d", id)

	d := decode[httpapi.ItemDetail](t, a.Do(t, "GET", path, nil, c))
	if d.Tagline != "Believe the unbelievable." || d.Summary != matrix.Summary || len(d.Releases) != 4 {
		t.Fatalf("detail %+v", d)
	}
	if d.Details == nil || !reflect.DeepEqual(*d.Details, httpapi.Details{Details: provider.Details{Runtime: 136}}) || string(d.Genres) != `["Action","Science Fiction"]` {
		t.Fatalf("details %+v, genres %s", d.Details, d.Genres)
	}
	// Region defaults to US: earliest US Release, not the earlier AU one.
	if d.PrimaryReleaseDate != "1999-03-31" {
		t.Fatalf("primary %q", d.PrimaryReleaseDate)
	}
	want := httpapi.Release{Country: "DE", ReleaseType: "theatrical", Date: "1999-06-17", Precision: "day"}
	found := false
	for _, r := range d.Releases {
		found = found || (r.Country == want.Country && r.ReleaseType == want.ReleaseType && r.Date == want.Date && r.Precision == want.Precision)
	}
	if !found {
		t.Fatalf("releases %+v", d.Releases)
	}
	a.Do(t, "GET", path, nil, c)
	if n := a.Provider.Fetches("movie/603"); n != 1 {
		t.Fatalf("fetches = %d, want 1", n)
	}
}

func TestOpenUnknownItem(t *testing.T) {
	a := apptest.New(t)
	if res := a.Do(t, "GET", "/api/items/42", nil, a.LoginAdmin(t)); res.Code != http.StatusNotFound {
		t.Fatalf("status %d", res.Code)
	}
}

func TestPrimaryReleaseDateFollowsRegion(t *testing.T) {
	a := apptest.New(t)
	a.Provider.Add(matrix)
	c := a.LoginAdmin(t)
	id := search(t, a, c, "matrix")[0].ID
	path := fmt.Sprintf("/api/items/%d", id)

	me := decode[httpapi.Me](t, a.Do(t, "PATCH", "/api/me", map[string]string{"region": "DE"}, c))
	if me.Region != "DE" {
		t.Fatalf("me %+v", me)
	}
	if d := decode[httpapi.ItemDetail](t, a.Do(t, "GET", path, nil, c)); d.PrimaryReleaseDate != "1999-06-17" {
		t.Fatalf("DE primary %q", d.PrimaryReleaseDate)
	}
	// No Release in FR: earliest anywhere (AU).
	a.Do(t, "PATCH", "/api/me", map[string]string{"region": "FR"}, c)
	if d := decode[httpapi.ItemDetail](t, a.Do(t, "GET", path, nil, c)); d.PrimaryReleaseDate != "1999-03-25" {
		t.Fatalf("FR primary %q", d.PrimaryReleaseDate)
	}
}

func TestRegionDefaultsFromSettings(t *testing.T) {
	a := apptest.New(t)
	a.Env["HYPER_DEFAULT_REGION"] = "GB"
	c := a.LoginAdmin(t)
	if me := decode[httpapi.Me](t, a.Do(t, "GET", "/api/me", nil, c)); me.Region != "GB" {
		t.Fatalf("me %+v", me)
	}
	if res := a.Do(t, "PATCH", "/api/me", map[string]string{"region": "germany"}, c); res.Code != http.StatusBadRequest {
		t.Fatalf("invalid region: status %d", res.Code)
	}
}

func TestTrackAndUntrack(t *testing.T) {
	a := apptest.New(t)
	a.Provider.Add(matrix)
	c := a.LoginAdmin(t)
	id := search(t, a, c, "matrix")[0].ID
	path := fmt.Sprintf("/api/library/%d", id)

	if res := a.Do(t, "PUT", path, struct{}{}, c); res.Code != http.StatusNoContent {
		t.Fatalf("track: status %d: %s", res.Code, res.Body)
	}
	if n := a.Provider.Fetches("movie/603"); n != 1 {
		t.Fatalf("track fetched %d times, want 1", n)
	}
	lib := decode[httpapi.Page[httpapi.ItemSummary]](t, a.Do(t, "GET", "/api/library", nil, c)).Items
	if len(lib) != 1 || lib[0].ID != id || !lib[0].Tracked || lib[0].PrimaryReleaseDate != "1999-03-31" {
		t.Fatalf("library %+v", lib)
	}
	if !search(t, a, c, "matrix")[0].Tracked {
		t.Fatal("search does not show tracked")
	}

	a.CreateLocalUser(t, "bob", "bob-password", "user")
	bob := a.Login(t, "bob", "bob-password")
	if lib := decode[httpapi.Page[httpapi.ItemSummary]](t, a.Do(t, "GET", "/api/library", nil, bob)).Items; len(lib) != 0 {
		t.Fatalf("bob sees %+v", lib)
	}

	if res := a.Do(t, "DELETE", path, struct{}{}, c); res.Code != http.StatusNoContent {
		t.Fatalf("untrack: status %d", res.Code)
	}
	if lib := decode[httpapi.Page[httpapi.ItemSummary]](t, a.Do(t, "GET", "/api/library", nil, c)).Items; len(lib) != 0 {
		t.Fatalf("library after untrack %+v", lib)
	}
}

func TestTrackUnknownItem(t *testing.T) {
	a := apptest.New(t)
	if res := a.Do(t, "PUT", "/api/library/42", struct{}{}, a.LoginAdmin(t)); res.Code != http.StatusNotFound {
		t.Fatalf("status %d", res.Code)
	}
}
