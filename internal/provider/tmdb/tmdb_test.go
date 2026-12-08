package tmdb_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"hyper/internal/provider"
	"hyper/internal/provider/tmdb"
)

const token = "test-read-token"

// replay serves files by request path, the layout the fixture recorder writes, from the first root that has the file.
func replay(t *testing.T, roots ...string) *tmdb.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, "bad auth", http.StatusUnauthorized)
			return
		}
		var b []byte
		err := os.ErrNotExist
		for _, root := range roots {
			if b, err = os.ReadFile(filepath.Join(root, r.URL.Path+".json")); err == nil {
				break
			}
		}
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	}))
	t.Cleanup(srv.Close)
	return &tmdb.Client{BaseURL: srv.URL, Token: func(context.Context) (string, error) { return token, nil }}
}

func TestFetchMovieTitanicRecorded(t *testing.T) {
	item, err := replay(t, "testdata").Fetch(context.Background(), "movie/597", "en")
	if err != nil {
		t.Fatal(err)
	}
	if item.ProviderID != "movie/597" || item.MediaType != provider.Movie || item.Name != "Titanic" || item.OriginalLang != "en" {
		t.Fatalf("item: %+v", item)
	}
	if item.Tagline != "Nothing on earth could come between them." || item.Cover != "https://image.tmdb.org/t/p/original/9xjZS2rlVxm8SFx8kPC3aIGCOYQ.jpg" {
		t.Fatalf("tagline/cover: %q %q", item.Tagline, item.Cover)
	}
	if item.Details.Runtime != 194 || !slices.Equal(item.Genres, []string{"Drama", "Romance"}) {
		t.Fatalf("details: %+v %v", item.Details, item.Genres)
	}
	want := map[[2]string]string{
		// US premiere 1997-12-14 and re-releases do not count; the earliest theatrical does.
		{"US", provider.Theatrical}: "1997-12-19",
		{"US", provider.Physical}:   "1998-09-01",
		// Limited (type 2, 2023) and theatrical (type 3, 1998) merge into one theatrical Release.
		{"DE", provider.Theatrical}: "1998-01-08",
		{"DE", provider.Physical}:   "1999-07-31",
		{"GB", provider.Theatrical}: "1998-01-23",
		{"GB", provider.Physical}:   "2012-09-10",
	}
	got := releases(item)
	for k, d := range want {
		if got[k] != d {
			t.Errorf("%v: got %q, want %q", k, got[k], d)
		}
	}
	if _, ok := got[[2]string{"DE", "tv"}]; ok {
		t.Error("TV airing became a Release")
	}
	for _, r := range item.Releases {
		if r.Precision != provider.Day {
			t.Errorf("precision %+v", r)
		}
		if r.ReleaseType != provider.Theatrical && r.ReleaseType != provider.Digital && r.ReleaseType != provider.Physical {
			t.Errorf("release type %+v", r)
		}
	}
}

func TestFetchMovieMatrixRecorded(t *testing.T) {
	item, err := replay(t, "testdata").Fetch(context.Background(), "movie/603", "en")
	if err != nil {
		t.Fatal(err)
	}
	got := releases(item)
	want := map[[2]string]string{
		{"US", provider.Theatrical}: "1999-03-31",
		{"US", provider.Digital}:    "2020-07-15",
		{"US", provider.Physical}:   "2018-05-22",
		{"DE", provider.Theatrical}: "1999-06-17",
		{"GB", provider.Theatrical}: "1999-06-11",
	}
	for k, d := range want {
		if got[k] != d {
			t.Errorf("%v: got %q, want %q", k, got[k], d)
		}
	}
	seen := map[[2]string]bool{}
	for _, r := range item.Releases {
		k := [2]string{r.Country, r.ReleaseType}
		if seen[k] {
			t.Errorf("duplicate Release %v", k)
		}
		seen[k] = true
	}
}

func TestFetchUnknownMovieIsNotFound(t *testing.T) {
	_, err := replay(t, "testdata").Fetch(context.Background(), "movie/1", "en")
	if !errors.Is(err, provider.ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestSearchHandmadeFixture(t *testing.T) {
	items, err := replay(t, "testdata/handmade").Search(context.Background(), "matrix", "en")
	if err != nil {
		t.Fatal(err)
	}
	// Movies and series in provider order; people are not Items.
	if len(items) != 3 {
		t.Fatalf("got %d items", len(items))
	}
	m := items[0]
	if m.ProviderID != "movie/603" || m.MediaType != provider.Movie || m.Name != "The Matrix" || m.Date != "1999-03-31" || m.Precision != provider.Day ||
		m.Cover != "https://image.tmdb.org/t/p/original/dXNAPwY7VrqMAo51EKhhCJfaGb5.jpg" || m.Releases != nil {
		t.Fatalf("first: %+v", m)
	}
	if m.Popularity != 45.9823 {
		t.Errorf("popularity %v", m.Popularity)
	}
	s := items[1]
	if s.ProviderID != "tv/1416" || s.MediaType != provider.Series || s.Name != "Grey's Matrix" || s.Date != "2005-03-27" || s.Precision != provider.Day {
		t.Fatalf("series: %+v", s)
	}
	u := items[2]
	if u.Date != "" || u.Precision != provider.TBA || u.Cover != "" || u.OriginalName != "マトリックス" {
		t.Fatalf("undated: %+v", u)
	}
}

func TestTokenNeverInErrors(t *testing.T) {
	c := &tmdb.Client{BaseURL: "http://127.0.0.1:1", Token: func(context.Context) (string, error) { return "secret-token-value", nil }}
	_, err := c.Fetch(context.Background(), "movie/603", "en")
	if err == nil || strings.Contains(err.Error(), "secret-token-value") {
		t.Fatalf("err = %v", err)
	}
}

func releases(item provider.Item) map[[2]string]string {
	m := map[[2]string]string{}
	for _, r := range item.Releases {
		m[[2]string{r.Country, r.ReleaseType}] = r.Date
	}
	return m
}
