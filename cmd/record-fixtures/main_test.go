package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	tmdbToken    = "tmdb-secret-token"
	twitchID     = "twitch-client-id"
	twitchSecret = "twitch-client-secret"
	igdbToken    = "igdb-access-token"
)

// fakeProviders serves TMDB, Twitch and IGDB from one server and records IGDB request times.
type fakeProviders struct {
	mu       sync.Mutex
	igdbHits []time.Time
}

func (f *fakeProviders) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/oauth2/token":
		if r.Method != http.MethodPost || r.FormValue("client_id") != twitchID || r.FormValue("client_secret") != twitchSecret || r.FormValue("grant_type") != "client_credentials" {
			http.Error(w, "bad token request", http.StatusBadRequest)
			return
		}
		io.WriteString(w, `{"access_token":"`+igdbToken+`","expires_in":5000000,"token_type":"bearer"}`)
	case strings.HasPrefix(r.URL.Path, "/3/"):
		if r.Header.Get("Authorization") != "Bearer "+tmdbToken {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		tmdb(w, r.URL.Path)
	case strings.HasPrefix(r.URL.Path, "/v4/"):
		f.mu.Lock()
		f.igdbHits = append(f.igdbHits, time.Now())
		f.mu.Unlock()
		if r.Method != http.MethodPost || r.Header.Get("Client-ID") != twitchID || r.Header.Get("Authorization") != "Bearer "+igdbToken {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		body, _ := io.ReadAll(r.Body)
		igdb(w, r.URL.Path, string(body))
	default:
		http.NotFound(w, r)
	}
}

func tmdb(w http.ResponseWriter, path string) {
	switch path {
	case "/3/movie/603":
		io.WriteString(w, `{"id":603,"title":"The Matrix"}`)
	case "/3/movie/603/release_dates":
		io.WriteString(w, `{"id":603,"results":[{"iso_3166_1":"US","release_dates":[{"release_date":"1999-03-31T00:00:00.000Z","type":3}]}]}`)
	case "/3/tv/1396":
		io.WriteString(w, `{"id":1396,"name":"Breaking Bad","networks":[{"id":174,"name":"AMC"}],"seasons":[{"season_number":0},{"season_number":1}]}`)
	case "/3/tv/1396/external_ids":
		io.WriteString(w, `{"id":1396,"tvdb_id":81189}`)
	case "/3/tv/1396/season/0", "/3/tv/1396/season/1":
		io.WriteString(w, `{"season_number":`+path[len(path)-1:]+`,"episodes":[{"episode_number":1,"air_date":"2008-01-20"}]}`)
	case "/3/network/174":
		io.WriteString(w, `{"id":174,"name":"AMC","origin_country":"US"}`)
	default:
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"status_code":34,"status_message":"The resource you requested could not be found."}`)
	}
}

func igdb(w http.ResponseWriter, path, body string) {
	switch {
	case path == "/v4/games" && strings.Contains(body, `where slug = "the-witcher-3-wild-hunt";`):
		io.WriteString(w, `[{"id":1942,"slug":"the-witcher-3-wild-hunt"}]`)
	case path == "/v4/release_dates" && strings.Contains(body, "where game = 1942;") && strings.Contains(body, "limit 500;"):
		io.WriteString(w, `[{"id":1,"game":1942,"y":2015,"m":5,"d":19,"date_format":1}]`)
	case path == "/v4/date_formats", path == "/v4/release_date_statuses", path == "/v4/release_date_regions":
		io.WriteString(w, `[{"id":1}]`)
	default:
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `[{"title":"unexpected query","status":400}]`)
	}
}

func runAgainstFake(t *testing.T, flags ...string) (string, *fakeProviders, error) {
	t.Helper()
	fake := &fakeProviders{}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	out := t.TempDir()
	env := map[string]string{
		"TMDB_TOKEN":           tmdbToken,
		"TWITCH_CLIENT_ID":     twitchID,
		"TWITCH_CLIENT_SECRET": twitchSecret,
	}
	args := append([]string{
		"-out", out,
		"-tmdb-url", srv.URL,
		"-igdb-url", srv.URL + "/v4",
		"-twitch-url", srv.URL + "/oauth2/token",
	}, flags...)
	err := run(args, func(k string) string { return env[k] }, io.Discard)
	return out, fake, err
}

func recordSample(t *testing.T) (string, *fakeProviders) {
	t.Helper()
	out, fake, err := runAgainstFake(t, "-movies", "603", "-series", "1396", "-games", "the-witcher-3-wild-hunt")
	if err != nil {
		t.Fatal(err)
	}
	return out, fake
}

func TestRecordsFixturesInReplayLayout(t *testing.T) {
	out, _ := recordSample(t)
	want := map[string]string{
		"tmdb/testdata/3/movie/603.json":                "The Matrix",
		"tmdb/testdata/3/movie/603/release_dates.json":  "1999-03-31",
		"tmdb/testdata/3/tv/1396.json":                  "Breaking Bad",
		"tmdb/testdata/3/tv/1396/external_ids.json":     "81189",
		"tmdb/testdata/3/tv/1396/season/0.json":         "2008-01-20",
		"tmdb/testdata/3/tv/1396/season/1.json":         "2008-01-20",
		"tmdb/testdata/3/network/174.json":              `"origin_country": "US"`,
		"igdb/testdata/v4/games/1942.json":              "the-witcher-3-wild-hunt",
		"igdb/testdata/v4/release_dates/game-1942.json": `"y": 2015`,
		"igdb/testdata/v4/date_formats.json":            `"id": 1`,
		"igdb/testdata/v4/release_date_statuses.json":   `"id": 1`,
		"igdb/testdata/v4/release_date_regions.json":    `"id": 1`,
	}
	for rel, substr := range want {
		b, err := os.ReadFile(filepath.Join(out, rel))
		if err != nil {
			t.Errorf("missing fixture: %v", err)
			continue
		}
		if !json.Valid(b) {
			t.Errorf("%s: invalid JSON", rel)
		}
		if !strings.Contains(string(b), substr) {
			t.Errorf("%s: want %q in\n%s", rel, substr, b)
		}
	}
}

func TestFixturesNeverContainCredentials(t *testing.T) {
	out, _ := recordSample(t)
	filepath.WalkDir(out, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, _ := os.ReadFile(p)
		for _, s := range []string{tmdbToken, twitchID, twitchSecret, igdbToken} {
			if strings.Contains(p, s) || strings.Contains(string(b), s) {
				t.Errorf("%s contains credential %q", p, s)
			}
		}
		return nil
	})
}

func TestIGDBRequestsStayUnderFourPerSecond(t *testing.T) {
	_, fake := recordSample(t)
	if len(fake.igdbHits) < 5 {
		t.Fatalf("want at least 5 IGDB requests, got %d", len(fake.igdbHits))
	}
	for i := 1; i < len(fake.igdbHits); i++ {
		if gap := fake.igdbHits[i].Sub(fake.igdbHits[i-1]); gap < 250*time.Millisecond {
			t.Errorf("IGDB request %d came %v after the previous one", i, gap)
		}
	}
}

func TestMissingCredentialsFail(t *testing.T) {
	err := run([]string{"-out", t.TempDir()}, func(string) string { return "" }, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "TMDB_TOKEN") {
		t.Fatalf("want error naming TMDB_TOKEN, got %v", err)
	}
}

func TestProviderErrorFailsWithoutLeakingCredentials(t *testing.T) {
	_, _, err := runAgainstFake(t, "-movies", "999", "-series", "", "-games", "")
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("want 404 error, got %v", err)
	}
	for _, s := range []string{tmdbToken, twitchID, twitchSecret, igdbToken} {
		if strings.Contains(err.Error(), s) {
			t.Errorf("error contains credential %q: %v", s, err)
		}
	}
}

func TestUnknownGameSlugFails(t *testing.T) {
	_, _, err := runAgainstFake(t, "-movies", "", "-series", "", "-games", "no-such-game")
	if err == nil {
		t.Fatal("want error for unknown slug")
	}
}
