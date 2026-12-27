package app_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"hyper/internal/apptest"
	"hyper/internal/httpapi"
	"hyper/internal/provider"
)

func TestCollectionsArePrivateToTheirOwner(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	a.CreateLocalUser(t, "bob", "bob-password", "user")
	bob := a.Login(t, "bob", "bob-password")

	res := a.Do(t, "POST", "/api/collections", map[string]string{"name": " Watch with Sam "}, c)
	if res.Code != http.StatusCreated {
		t.Fatalf("create: status %d: %s", res.Code, res.Body)
	}
	res.Code = http.StatusOK
	col := decode[httpapi.Collection](t, res)
	if col.Name != "Watch with Sam" {
		t.Fatalf("created %+v", col)
	}
	path := fmt.Sprintf("/api/collections/%d", col.ID)

	if res := a.Do(t, "POST", "/api/collections", map[string]string{"name": "  "}, c); res.Code != http.StatusBadRequest {
		t.Fatalf("blank name: status %d", res.Code)
	}
	if got := decode[httpapi.Page[httpapi.Collection]](t, a.Do(t, "GET", "/api/collections", nil, bob)); got.Total != 0 || len(got.Items) != 0 {
		t.Fatalf("bob sees %+v", got)
	}
	for _, m := range []string{"PATCH", "DELETE"} {
		if res := a.Do(t, m, path, map[string]string{"name": "mine"}, bob); res.Code != http.StatusNotFound {
			t.Fatalf("bob %s: status %d", m, res.Code)
		}
	}
	if res := a.Do(t, "GET", path+"/items", nil, bob); res.Code != http.StatusNotFound {
		t.Fatalf("bob lists items: status %d", res.Code)
	}

	renamed := decode[httpapi.Collection](t, a.Do(t, "PATCH", path, map[string]string{"name": "Sci-fi"}, c))
	if renamed != (httpapi.Collection{ID: col.ID, Name: "Sci-fi"}) {
		t.Fatalf("renamed %+v", renamed)
	}
	if got := decode[httpapi.Page[httpapi.Collection]](t, a.Do(t, "GET", "/api/collections", nil, c)); got.Total != 1 || got.Items[0] != renamed {
		t.Fatalf("list %+v", got)
	}

	if res := a.Do(t, "DELETE", path, struct{}{}, c); res.Code != http.StatusNoContent {
		t.Fatalf("delete: status %d", res.Code)
	}
	if got := decode[httpapi.Page[httpapi.Collection]](t, a.Do(t, "GET", "/api/collections", nil, c)); got.Total != 0 {
		t.Fatalf("after delete %+v", got)
	}
}

func items(t *testing.T, a *apptest.App, c *http.Cookie, path string) httpapi.Page[httpapi.ItemSummary] {
	t.Helper()
	return decode[httpapi.Page[httpapi.ItemSummary]](t, a.Do(t, "GET", path, nil, c))
}

func names(p httpapi.Page[httpapi.ItemSummary]) string {
	out := []string{}
	for _, it := range p.Items {
		out = append(out, it.Name)
	}
	return fmt.Sprint(out)
}

func newCollection(t *testing.T, a *apptest.App, c *http.Cookie, name string) string {
	t.Helper()
	res := a.Do(t, "POST", "/api/collections", map[string]string{"name": name}, c)
	res.Code = http.StatusOK
	return fmt.Sprintf("/api/collections/%d", decode[httpapi.Collection](t, res).ID)
}

func collectionID(path string) int64 {
	var id int64
	fmt.Sscanf(path, "/api/collections/%d", &id)
	return id
}

func TestAddingToCollectionTracksAndUntrackingRemovesEverywhere(t *testing.T) {
	a := apptest.New(t)
	a.Provider.Add(matrix)
	c := a.LoginAdmin(t)
	id := search(t, a, c, "matrix")[0].ID
	sciFi, favs := newCollection(t, a, c, "Sci-fi"), newCollection(t, a, c, "Favourites")

	for _, col := range []string{sciFi, favs} {
		if res := a.Do(t, "PUT", fmt.Sprintf("%s/items/%d", col, id), struct{}{}, c); res.Code != http.StatusNoContent {
			t.Fatalf("add: status %d: %s", res.Code, res.Body)
		}
	}
	if got := items(t, a, c, "/api/library"); got.Total != 1 || got.Items[0].ID != id || got.Items[0].PrimaryReleaseDate != "1999-03-31" {
		t.Fatalf("library %+v", got)
	}
	if got := items(t, a, c, sciFi+"/items"); got.Total != 1 || got.Items[0].Name != "The Matrix" {
		t.Fatalf("collection %+v", got)
	}

	a.CreateLocalUser(t, "bob", "bob-password", "user")
	bob := a.Login(t, "bob", "bob-password")
	if res := a.Do(t, "PUT", fmt.Sprintf("%s/items/%d", sciFi, id), struct{}{}, bob); res.Code != http.StatusNotFound {
		t.Fatalf("bob adds: status %d", res.Code)
	}
	if got := items(t, a, bob, "/api/library"); got.Total != 0 {
		t.Fatalf("bob library %+v", got)
	}

	if res := a.Do(t, "DELETE", fmt.Sprintf("%s/items/%d", favs, id), struct{}{}, c); res.Code != http.StatusNoContent {
		t.Fatalf("remove: status %d", res.Code)
	}
	if got := items(t, a, c, favs+"/items"); got.Total != 0 {
		t.Fatalf("favourites after remove %+v", got)
	}
	if got := items(t, a, c, "/api/library"); got.Total != 1 {
		t.Fatalf("removing from a Collection untracked: %+v", got)
	}
	if got := detail(t, a, c, id).Collections; fmt.Sprint(got) != fmt.Sprint([]int64{collectionID(sciFi)}) {
		t.Fatalf("detail collections %v, want only %s", got, sciFi)
	}
	if got := detail(t, a, bob, id).Collections; len(got) != 0 {
		t.Fatalf("bob sees collections %v", got)
	}

	a.Do(t, "PUT", fmt.Sprintf("%s/items/%d", favs, id), struct{}{}, c)
	if res := a.Do(t, "DELETE", fmt.Sprintf("/api/library/%d", id), struct{}{}, c); res.Code != http.StatusNoContent {
		t.Fatalf("untrack: status %d", res.Code)
	}
	for _, col := range []string{sciFi, favs} {
		if got := items(t, a, c, col+"/items"); got.Total != 0 {
			t.Fatalf("%s after untrack %+v", col, got)
		}
	}
	if got := items(t, a, c, "/api/library"); got.Total != 0 {
		t.Fatalf("library after untrack %+v", got)
	}
}

func TestAddingUnknownItemToCollection(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	col := newCollection(t, a, c, "Sci-fi")
	if res := a.Do(t, "PUT", col+"/items/42", struct{}{}, c); res.Code != http.StatusNotFound {
		t.Fatalf("status %d", res.Code)
	}
}

func dated(pid, name, mediaType, date, precision string) provider.Item {
	return provider.Item{ProviderID: pid, MediaType: mediaType, Name: name, OriginalName: name, OriginalLang: "en", Date: date, Precision: precision}
}

// track adds each Item to the fake Provider, finds it by name and PUTs it under path, one second apart.
func track(t *testing.T, a *apptest.App, c *http.Cookie, path string, all ...provider.Item) {
	t.Helper()
	for _, it := range all {
		a.Provider.Add(it)
		id := search(t, a, c, url.QueryEscape(it.Name))[0].ID
		if res := a.Do(t, "PUT", fmt.Sprintf("%s/%d", path, id), struct{}{}, c); res.Code != http.StatusNoContent {
			t.Fatalf("track %s: status %d", it.Name, res.Code)
		}
		a.Clock.Advance(time.Second)
	}
}

func TestLibrarySplitsIntoUpcomingAndReleased(t *testing.T) {
	a := apptest.New(t) // today is 2026-06-01
	c := a.LoginAdmin(t)
	if _, err := a.DB.Exec(`UPDATE users SET time_zone = 'UTC' WHERE username = 'admin'`); err != nil {
		t.Fatal(err)
	}
	track(t, a, c, "/api/library",
		matrix,
		dated("movie/0", "Someday", provider.Movie, "", provider.TBA),
		dated("movie/1", "Out Today", provider.Movie, "2026-06-01", provider.Day),
		dated("movie/2", "Next Month", provider.Movie, "2026-07-15", provider.Day),
		dated("movie/3", "This June", provider.Movie, "2026-06-01", provider.Month),
		dated("movie/4", "First Quarter", provider.Movie, "2026-01-01", provider.Quarter),
		dated("movie/5", "This Year", provider.Movie, "2026-01-01", provider.Year),
		dated("tv/1", "Old Show", provider.Series, "2001-01-01", provider.Day),
	)

	if got := names(items(t, a, c, "/api/library?list=upcoming")); got != "[Old Show This Year This June Next Month Someday]" {
		t.Fatalf("upcoming %s", got)
	}
	if got := names(items(t, a, c, "/api/library?list=released")); got != "[Out Today First Quarter The Matrix]" {
		t.Fatalf("released %s", got)
	}
	if got := items(t, a, c, "/api/library"); got.Total != 8 {
		t.Fatalf("library total %d", got.Total)
	}

	a.Clock.Set(time.Date(2026, 7, 1, 6, 0, 0, 0, time.UTC)) // within the 30-day session
	if got := names(items(t, a, c, "/api/library?list=released")); got != "[This June Out Today First Quarter The Matrix]" {
		t.Fatalf("released in July %s", got)
	}
	if res := a.Do(t, "GET", "/api/library?list=soon", nil, c); res.Code != http.StatusBadRequest {
		t.Fatalf("bad list: status %d", res.Code)
	}
}

func TestLibraryFiltersByMediaType(t *testing.T) {
	a := apptest.New(t) // today is 2026-06-01
	c := a.LoginAdmin(t)
	track(t, a, c, "/api/library",
		dated("movie/1", "Old Film", provider.Movie, "2001-01-01", provider.Day),
		dated("movie/2", "New Film", provider.Movie, "2027-01-01", provider.Day),
		dated("tv/1", "Old Show", provider.Series, "2001-01-01", provider.Day),
		dated("game/1", "New Game", provider.Game, "2027-02-01", provider.Day),
	)

	for query, want := range map[string]string{
		"type=movie":                "[New Film Old Film]",
		"list=upcoming&type=movie":  "[New Film]",
		"list=released&type=movie":  "[Old Film]",
		"list=upcoming&type=series": "[Old Show]",
		"list=released&type=series": "[]",
		"list=upcoming&type=game":   "[New Game]",
		"list=upcoming&type=":       "[Old Show New Film New Game]",
	} {
		if got := names(items(t, a, c, "/api/library?"+query)); got != want {
			t.Errorf("%s: got %s, want %s", query, got, want)
		}
	}
	if got := items(t, a, c, "/api/library?type=movie&limit=1"); got.Total != 2 {
		t.Errorf("movie total %d", got.Total)
	}
	if res := a.Do(t, "GET", "/api/library?type=book", nil, c); res.Code != http.StatusBadRequest {
		t.Errorf("bad type: status %d", res.Code)
	}
}

func TestListsArePaged(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	col := newCollection(t, a, c, "All")
	for i := range 5 {
		track(t, a, c, col+"/items", dated(fmt.Sprintf("movie/%d", i), fmt.Sprintf("Movie %d", i), provider.Movie, "2027-01-01", provider.Day))
		newCollection(t, a, c, fmt.Sprintf("Col %d", i))
	}

	for _, path := range []string{"/api/library", col + "/items"} {
		if got := items(t, a, c, path+"?offset=1&limit=2"); got.Total != 5 || names(got) != "[Movie 3 Movie 2]" {
			t.Fatalf("%s page %+v", path, got)
		}
		if got := items(t, a, c, path+"?offset=4&limit=2"); names(got) != "[Movie 0]" {
			t.Fatalf("%s last page %+v", path, got)
		}
		if got := items(t, a, c, path+"?offset=9"); got.Total != 5 || len(got.Items) != 0 {
			t.Fatalf("%s past the end %+v", path, got)
		}
	}
	if got := decode[httpapi.Page[httpapi.Collection]](t, a.Do(t, "GET", "/api/collections?offset=9", nil, c)); got.Total != 6 {
		t.Fatalf("collections past the end %+v", got)
	}
	if got := decode[httpapi.Page[httpapi.User]](t, a.Do(t, "GET", "/api/users?offset=9", nil, c)); got.Total != 1 {
		t.Fatalf("users past the end %+v", got)
	}
	cols := decode[httpapi.Page[httpapi.Collection]](t, a.Do(t, "GET", "/api/collections?limit=2", nil, c))
	if cols.Total != 6 || len(cols.Items) != 2 || cols.Items[0].Name != "All" {
		t.Fatalf("collections %+v", cols)
	}
	for _, q := range []string{"limit=0", "limit=201", "offset=-1", "limit=x"} {
		if res := a.Do(t, "GET", "/api/library?"+q, nil, c); res.Code != http.StatusBadRequest {
			t.Fatalf("%s: status %d", q, res.Code)
		}
	}
}
