package igdb_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"hyper/internal/provider"
	"hyper/internal/provider/igdb"
)

const (
	clientID     = "test-client-id"
	clientSecret = "test-client-secret"
	accessToken  = "test-access-token"
)

var (
	whereID     = regexp.MustCompile(`where id = (\d+);`)
	whereGame   = regexp.MustCompile(`where game = (\d+);`)
	whereGameID = regexp.MustCompile(`where game_id = (\d+);`)
)

// replay serves the recorded layout: games by ID, release dates by game, and searches from root/handmade.
func replay(t *testing.T, root string, tokens *atomic.Int32) *igdb.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth2/token" {
			if r.PostFormValue("client_id") != clientID || r.PostFormValue("client_secret") != clientSecret || r.PostFormValue("grant_type") != "client_credentials" {
				http.Error(w, "bad credentials", http.StatusBadRequest)
				return
			}
			if tokens != nil {
				tokens.Add(1)
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"access_token":%q,"expires_in":5000000,"token_type":"bearer"}`, accessToken)
			return
		}
		if r.Method != http.MethodPost || r.Header.Get("Client-ID") != clientID || r.Header.Get("Authorization") != "Bearer "+accessToken {
			http.Error(w, "bad auth", http.StatusUnauthorized)
			return
		}
		b, _ := io.ReadAll(r.Body)
		body := string(b)
		var file string
		switch {
		case r.URL.Path == "/v4/games" && strings.HasPrefix(body, "search "):
			file = "handmade/v4/games/search.json"
		case r.URL.Path == "/v4/games" && strings.Contains(body, " sort "):
			file = "handmade/v4/games/list.json"
		case r.URL.Path == "/v4/games" && whereID.MatchString(body):
			file = "v4/games/" + whereID.FindStringSubmatch(body)[1] + ".json"
		case r.URL.Path == "/v4/release_dates" && whereGame.MatchString(body):
			file = "v4/release_dates/game-" + whereGame.FindStringSubmatch(body)[1] + ".json"
		case r.URL.Path == "/v4/game_time_to_beats" && whereGameID.MatchString(body):
			file = "v4/game_time_to_beats/game-" + whereGameID.FindStringSubmatch(body)[1] + ".json"
		}
		data, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			// A hand-made root holds only the files it changes; the rest are recorded.
			data, err = os.ReadFile(filepath.Join("testdata", file))
		}
		if file == "" || err != nil {
			// IGDB answers an unknown ID with an empty array.
			data = []byte("[]")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return &igdb.Client{
		BaseURL:  srv.URL + "/v4",
		TokenURL: srv.URL + "/oauth2/token",
		Credentials: func(context.Context) (string, string, error) {
			return clientID, clientSecret, nil
		},
		Interval: time.Millisecond,
	}
}

func releases(item provider.Item) map[[2]string]provider.Release {
	m := map[[2]string]provider.Release{}
	for _, r := range item.Releases {
		m[[2]string{r.PlatformName, r.Region}] = r
	}
	return m
}

func TestFetchWitcher3Recorded(t *testing.T) {
	item, err := replay(t, "testdata", nil).Fetch(context.Background(), "1942", "en")
	if err != nil {
		t.Fatal(err)
	}
	if item.ProviderID != "1942" || item.MediaType != provider.Game || item.Name != "The Witcher 3: Wild Hunt" || item.OriginalName != item.Name ||
		!strings.HasPrefix(item.Summary, "The Witcher 3: Wild Hunt is an open-world") {
		t.Fatalf("item: %+v", item)
	}
	if item.Popularity != 179+5597 {
		t.Errorf("popularity %v, want hypes plus total_rating_count", item.Popularity)
	}
	if item.Date != "2015-05-19" || item.Precision != provider.Day {
		t.Fatalf("headline date %q %q", item.Date, item.Precision)
	}
	want := map[[2]string]string{
		{"PC (Microsoft Windows)", "worldwide"}: "2015-05-19",
		{"PlayStation 4", "worldwide"}:          "2015-05-19",
		{"Xbox One", "worldwide"}:               "2015-05-19",
		{"Nintendo Switch", "worldwide"}:        "2021-01-28",
		{"PlayStation 5", "worldwide"}:          "2022-12-14",
		{"Xbox Series X|S", "worldwide"}:        "2022-12-14",
	}
	got := releases(item)
	if len(got) != len(want) {
		t.Fatalf("releases: %+v", item.Releases)
	}
	for k, d := range want {
		if r := got[k]; r.Date != d || r.Precision != provider.Day || r.Country != "" || r.ReleaseType != "" {
			t.Errorf("%v: got %+v, want %s", k, r, d)
		}
	}
	if pc := got[[2]string{"PC (Microsoft Windows)", "worldwide"}]; pc.Platform != "6" {
		t.Errorf("PC key %q, want the IGDB platform ID 6", pc.Platform)
	}
}

func TestFetchEldenRingRecorded(t *testing.T) {
	item, err := replay(t, "testdata", nil).Fetch(context.Background(), "119133", "en")
	if err != nil {
		t.Fatal(err)
	}
	got := releases(item)
	if r := got[[2]string{"Nintendo Switch 2", "worldwide"}]; r.Date != "2026-08-28" || r.Precision != provider.Day {
		t.Fatalf("switch 2: %+v", r)
	}
	if r := got[[2]string{"PlayStation 5", "worldwide"}]; r.Date != "2022-02-25" {
		t.Fatalf("ps5: %+v", r)
	}
	if item.Date != "2022-02-25" {
		t.Fatalf("headline %q", item.Date)
	}
}

func TestFetchUndatedGameRecorded(t *testing.T) {
	item, err := replay(t, "testdata", nil).Fetch(context.Background(), "81249", "en")
	if err != nil {
		t.Fatal(err)
	}
	if item.Date != "" || item.Precision != provider.TBA || len(item.Releases) != 2 {
		t.Fatalf("item: %q %q %+v", item.Date, item.Precision, item.Releases)
	}
	for _, r := range item.Releases {
		if r.Date != "" || r.Precision != provider.TBA || r.Region != "worldwide" {
			t.Errorf("release %+v", r)
		}
	}
}

func TestFetchUnknownGameIsNotFound(t *testing.T) {
	c := replay(t, "testdata", nil)
	for _, id := range []string{"1", "movie/603"} {
		if _, err := c.Fetch(context.Background(), id, "en"); !errors.Is(err, provider.ErrNotFound) {
			t.Fatalf("%s: err = %v", id, err)
		}
	}
}

// The handmade search fixture covers the month, quarter and year date_format values and the non-Release statuses.
func TestSearchHandmadeFixture(t *testing.T) {
	items, err := replay(t, "testdata", nil).Search(context.Background(), "hollow", "en")
	if err != nil {
		t.Fatal(err)
	}
	type headline struct{ id, name, date, precision string }
	want := []headline{
		{"115", "Month Game", "2027-03-01", provider.Month},
		{"116", "Quarter Game", "2026-07-01", provider.Quarter},
		{"117", "Year Game", "2028-01-01", provider.Year},
		{"118", "Q4 Day Game", "2026-10-01", provider.Quarter},
		{"119", "Early Access Game", "", provider.TBA},
		{"120", "No Dates Game", "", provider.TBA},
	}
	if len(items) != len(want) {
		t.Fatalf("got %d items", len(items))
	}
	for i, w := range want {
		it := items[i]
		got := headline{it.ProviderID, it.Name, it.Date, it.Precision}
		if i == 0 && it.Popularity != 12 {
			t.Errorf("popularity %v", it.Popularity)
		}
		if got != w || it.MediaType != provider.Game || it.Releases != nil {
			t.Errorf("item %d: got %+v, want %+v", i, it, w)
		}
	}
}

// bodyRecorder keeps the body of the last games request.
type bodyRecorder struct{ last string }

func (b *bodyRecorder) RoundTrip(r *http.Request) (*http.Response, error) {
	if strings.HasSuffix(r.URL.Path, "/games") {
		raw, _ := io.ReadAll(r.Body)
		b.last = string(raw)
		r.Body = io.NopCloser(strings.NewReader(b.last))
	}
	return http.DefaultTransport.RoundTrip(r)
}

// The handmade list fixture follows the documented games response shape; no list responses were recorded.
func TestListHandmadeFixture(t *testing.T) {
	c := replay(t, "testdata", nil)
	rec := &bodyRecorder{}
	c.HTTP = &http.Client{Transport: rec}
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	c.Now = func() time.Time { return now }
	for _, tc := range []struct{ list, where string }{
		{"upcoming", fmt.Sprintf("where first_release_date > %d & cover != null; sort hypes desc; limit 60;", now.Unix())},
		{"popular", "where total_rating_count != null; sort total_rating_count desc; limit 60;"},
		{"trending", fmt.Sprintf("where first_release_date >= %d & first_release_date <= %d; sort hypes desc; limit 60;", now.AddDate(0, 0, -30).Unix(), now.Unix())},
	} {
		items, err := c.List(context.Background(), tc.list, provider.Game, "en")
		if err != nil {
			t.Fatalf("%s: %v", tc.list, err)
		}
		if !strings.Contains(rec.last, tc.where) {
			t.Errorf("%s: query %q lacks %q", tc.list, rec.last, tc.where)
		}
		if len(items) != 2 || items[0].ProviderID != "301" || items[0].Date != "2026-09-17" || items[0].Precision != provider.Day ||
			items[0].Popularity != 290 || items[0].MediaType != provider.Game || items[0].Releases != nil {
			t.Fatalf("%s: %+v", tc.list, items)
		}
		// Named by the game's platforms, else by its Releases.
		if want := []provider.Platform{{ID: "6", Name: "PC (Microsoft Windows)"}, {ID: "8", Name: "PlayStation 2"}, {ID: "34", Name: "Android"}, {ID: "167", Name: "PlayStation 5"}}; !slices.Equal(items[0].Platforms, want) {
			t.Errorf("%s: platforms %+v", tc.list, items[0].Platforms)
		}
		if want := []string{"Adventure", "Shooter"}; !slices.Equal(items[0].Genres, want) {
			t.Errorf("%s: genres %q", tc.list, items[0].Genres)
		}
		if it := items[1]; it.Name != "Listed TBD Game" || it.Date != "" || it.Precision != provider.TBA {
			t.Fatalf("%s: %+v", tc.list, it)
		}
	}
	if _, err := c.List(context.Background(), "popular", provider.Movie, "en"); !errors.Is(err, errors.ErrUnsupported) {
		t.Errorf("movies: %v", err)
	}
}

func TestTokenIsReused(t *testing.T) {
	var tokens atomic.Int32
	c := replay(t, "testdata", &tokens)
	for range 2 {
		if _, err := c.Fetch(context.Background(), "1942", "en"); err != nil {
			t.Fatal(err)
		}
	}
	if n := tokens.Load(); n != 1 {
		t.Fatalf("token requests = %d, want 1", n)
	}
}

func TestRequestsAreRateLimited(t *testing.T) {
	c := replay(t, "testdata", nil)
	c.Interval = 0
	start := time.Now()
	// Each Fetch makes two IGDB requests: 6 requests need at least 5 intervals of 250 ms.
	for range 3 {
		if _, err := c.Fetch(context.Background(), "1942", "en"); err != nil {
			t.Fatal(err)
		}
	}
	if d := time.Since(start); d < 1250*time.Millisecond {
		t.Fatalf("6 requests took %v", d)
	}
}

func TestSecretNeverInErrors(t *testing.T) {
	c := &igdb.Client{
		BaseURL: "http://127.0.0.1:1/v4", TokenURL: "http://127.0.0.1:1/oauth2/token",
		Credentials: func(context.Context) (string, string, error) { return clientID, "secret-value", nil },
		Interval:    time.Millisecond,
	}
	_, err := c.Fetch(context.Background(), "1942", "en")
	if err == nil || strings.Contains(err.Error(), "secret-value") {
		t.Fatalf("err = %v", err)
	}
}

func TestRegion(t *testing.T) {
	for country, want := range map[string]string{"DE": "europe", "GB": "europe", "US": "north_america", "JP": "japan", "AU": "australia", "BR": "brazil", "KR": "korea", "ZA": ""} {
		if got := (&igdb.Client{}).GameRegion(country); got != want {
			t.Errorf("%s: got %q, want %q", country, got, want)
		}
	}
}
