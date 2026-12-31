package tmdb_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"hyper/internal/provider"
	"hyper/internal/provider/tmdb"

	"golang.org/x/time/rate"
)

const token = "test-read-token"

func TestRequestsArePaced(t *testing.T) {
	c := replay(t, "testdata/handmade")
	c.Limit = rate.NewLimiter(rate.Every(100*time.Millisecond), 1)
	start := time.Now()
	for range 3 {
		if _, err := c.Search(context.Background(), "matrix", "en"); err != nil {
			t.Fatal(err)
		}
	}
	if d := time.Since(start); d < 200*time.Millisecond {
		t.Fatalf("3 requests took %v, want them spaced 100ms apart", d)
	}
}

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
	if item.Tagline != "Nothing on earth could come between them." || item.Cover != "https://image.tmdb.org/t/p/w500/9xjZS2rlVxm8SFx8kPC3aIGCOYQ.jpg" {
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
		m.Cover != "https://image.tmdb.org/t/p/w500/dXNAPwY7VrqMAo51EKhhCJfaGb5.jpg" || m.Releases != nil {
		t.Fatalf("first: %+v", m)
	}
	if want := []string{"Action", "Science Fiction"}; !slices.Equal(m.Genres, want) {
		t.Errorf("genres %q", m.Genres)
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

// The handmade list fixtures follow the documented TMDB response shape; no list responses were recorded.
func TestListHandmadeFixtures(t *testing.T) {
	c := replay(t, "testdata/handmade")
	c.Now = func() time.Time { return time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC) }
	for _, tc := range []struct{ list, mediaType, want string }{
		{"upcoming", provider.Movie, "movie/1001"},
		{"popular", provider.Movie, "movie/1011"},
		{"trending", provider.Movie, "movie/1021"},
		{"upcoming", provider.Series, "tv/2001"},
		{"popular", provider.Series, "tv/2011"},
		{"trending", provider.Series, "tv/2021"},
	} {
		items, err := c.List(context.Background(), tc.list, tc.mediaType, "en")
		if err != nil {
			t.Fatalf("%s %s: %v", tc.list, tc.mediaType, err)
		}
		var ids []string
		for _, it := range items {
			if it.MediaType != tc.mediaType || it.Releases != nil {
				t.Errorf("%s %s: %+v", tc.list, tc.mediaType, it)
			}
			ids = append(ids, it.ProviderID)
		}
		if got := strings.Join(ids, " "); got != tc.want {
			t.Errorf("%s %s: got %q, want %q", tc.list, tc.mediaType, got, tc.want)
		}
	}
	items, _ := c.List(context.Background(), "upcoming", provider.Movie, "en")
	if m := items[0]; m.Name != "Upcoming One" || m.Date != "2026-06-19" || m.Precision != provider.Day || m.Cover != "https://image.tmdb.org/t/p/w500/upPoster1.jpg" || m.Popularity != 310.5 {
		t.Errorf("dated: %+v", m)
	}
	series, _ := c.List(context.Background(), "popular", provider.Series, "en")
	if want := []string{"Sci-Fi & Fantasy"}; !slices.Equal(series[0].Genres, want) {
		t.Errorf("series genres %q", series[0].Genres)
	}
	if s := series[0]; s.Name != "Popular Show" || s.OriginalName != "人気番組" || s.Date != "2023-01-05" {
		t.Errorf("series: %+v", s)
	}
	if _, err := c.List(context.Background(), "popular", provider.Game, "en"); !errors.Is(err, errors.ErrUnsupported) {
		t.Errorf("games: %v", err)
	}
}

func TestListPages(t *testing.T) {
	for _, tc := range []struct {
		total int
		want  string
	}{
		{1, "movie/1 movie/2"},
		{2, "movie/1 movie/2 movie/3"},
		{9, "movie/1 movie/2 movie/3 movie/4"},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			// Each page repeats the last entry of the one before.
			fmt.Fprintf(w, `{"results": [{"id": %d}, {"id": %d}], "total_pages": %d}`, page, page+1, tc.total)
		}))
		defer srv.Close()
		c := &tmdb.Client{BaseURL: srv.URL, Token: func(context.Context) (string, error) { return "token", nil }}
		items, err := c.List(context.Background(), "popular", provider.Movie, "en")
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, it := range items {
			ids = append(ids, it.ProviderID)
		}
		if got := strings.Join(ids, " "); got != tc.want {
			t.Errorf("%d pages: got %q, want %q", tc.total, got, tc.want)
		}
	}
}

func TestUpcomingAsksForFutureDates(t *testing.T) {
	var got url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		fmt.Fprint(w, `{"results": [], "total_pages": 1}`)
	}))
	defer srv.Close()
	c := &tmdb.Client{BaseURL: srv.URL, Token: func(context.Context) (string, error) { return "token", nil },
		Now: func() time.Time { return time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC) }}
	for mediaType, field := range map[string]string{provider.Movie: "primary_release_date.gte", provider.Series: "first_air_date.gte"} {
		if _, err := c.List(context.Background(), "upcoming", mediaType, "en"); err != nil {
			t.Fatal(err)
		}
		if got.Get(field) != "2026-07-01" || got.Get("sort_by") != "popularity.desc" {
			t.Errorf("%s: query %v", mediaType, got)
		}
	}
}

func TestUpcomingSkipsObscureItems(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"results": [{"id": 1, "poster_path": "/a.jpg", "popularity": 3}, {"id": 2, "popularity": 50}, {"id": 3, "poster_path": "/c.jpg", "popularity": 2.9}], "total_pages": 1}`)
	}))
	defer srv.Close()
	c := &tmdb.Client{BaseURL: srv.URL, Token: func(context.Context) (string, error) { return "token", nil }, Now: time.Now}
	for list, want := range map[string]int{"upcoming": 1, "popular": 3} {
		for _, mediaType := range []string{provider.Movie, provider.Series} {
			items, err := c.List(context.Background(), list, mediaType, "en")
			if err != nil {
				t.Fatal(err)
			}
			if len(items) != want {
				t.Errorf("%s %s: %d Items, want %d", list, mediaType, len(items), want)
			}
		}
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
