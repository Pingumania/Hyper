// Command record-fixtures records real TMDB v3 and IGDB v4 responses as test fixtures
// for the provider adapters.
//
// Run from the repo root:
//
//	TMDB_TOKEN=... TWITCH_CLIENT_ID=... TWITCH_CLIENT_SECRET=... go run ./cmd/record-fixtures
//
// TMDB_TOKEN is the TMDB "API Read Access Token" (sent as a Bearer header). The Twitch
// client ID and secret are exchanged for an IGDB access token. Credentials travel only in
// headers and form bodies, so fixture files and paths never contain them.
//
// Layout under -out (default internal/provider), one pretty-printed JSON file per response:
//
//	tmdb/testdata/<request path>.json               e.g. 3/movie/603.json, 3/tv/1396/season/1.json
//	igdb/testdata/v4/games/<id>.json                fields *; where slug = "<slug>";
//	igdb/testdata/v4/release_dates/game-<id>.json   fields *; where game = <id>; limit 500;
//	igdb/testdata/v4/<endpoint>.json                fields *; limit 500; for date_formats,
//	                                                release_date_statuses, release_date_regions
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// igdbInterval keeps IGDB under its limit of 4 requests per second, with margin for network jitter.
const igdbInterval = 300 * time.Millisecond

func main() {
	if err := run(os.Args[1:], os.Getenv, os.Stdout); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "record-fixtures:", err)
		os.Exit(1)
	}
}

func run(args []string, getenv func(string) string, stdout io.Writer) error {
	fs := flag.NewFlagSet("record-fixtures", flag.ContinueOnError)
	fs.SetOutput(stdout)
	out := fs.String("out", "internal/provider", "fixture root directory")
	// Titanic and The Matrix: many countries and re-releases. Breaking Bad (AMC), Grey's Anatomy (ABC): US network.
	// Stranger Things (Netflix), The Boys (Prime Video): streaming. Attack on Titan: anime.
	movies := fs.String("movies", "597,603", "comma-separated TMDB movie IDs")
	series := fs.String("series", "1396,1416,66732,76479,1429", "comma-separated TMDB series IDs")
	// The Witcher 3, Elden Ring: several platforms and regions. The Elder Scrolls VI: imprecise date.
	games := fs.String("games", "the-witcher-3-wild-hunt,elden-ring,the-elder-scrolls-vi", "comma-separated IGDB game slugs")
	tmdbURL := fs.String("tmdb-url", "https://api.themoviedb.org", "TMDB base URL")
	igdbURL := fs.String("igdb-url", "https://api.igdb.com/v4", "IGDB base URL")
	twitchURL := fs.String("twitch-url", "https://id.twitch.tv/oauth2/token", "Twitch OAuth token URL")
	fs.Usage = func() {
		fmt.Fprintln(stdout, "Usage: TMDB_TOKEN=... TWITCH_CLIENT_ID=... TWITCH_CLIENT_SECRET=... go run ./cmd/record-fixtures [flags]")
		fmt.Fprintln(stdout, "Writes <out>/tmdb/testdata/<request path>.json and <out>/igdb/testdata/v4/... fixtures.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}

	var missing []string
	for _, k := range []string{"TMDB_TOKEN", "TWITCH_CLIENT_ID", "TWITCH_CLIENT_SECRET"} {
		if getenv(k) == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing env: %s", strings.Join(missing, ", "))
	}

	r := &recorder{
		client:    &http.Client{Timeout: 30 * time.Second},
		out:       *out,
		log:       stdout,
		tmdbURL:   strings.TrimSuffix(*tmdbURL, "/"),
		tmdbToken: getenv("TMDB_TOKEN"),
		igdbURL:   strings.TrimSuffix(*igdbURL, "/"),
		clientID:  getenv("TWITCH_CLIENT_ID"),
	}
	for _, id := range split(*movies) {
		if err := r.movie(id); err != nil {
			return err
		}
	}
	networks := map[int]bool{}
	for _, id := range split(*series) {
		if err := r.series(id, networks); err != nil {
			return err
		}
	}
	if err := r.igdbLogin(*twitchURL, getenv("TWITCH_CLIENT_SECRET")); err != nil {
		return err
	}
	for _, slug := range split(*games) {
		if err := r.game(slug); err != nil {
			return err
		}
	}
	for _, endpoint := range []string{"date_formats", "release_date_statuses", "release_date_regions"} {
		body, err := r.igdb(endpoint, "fields *; limit 500;")
		if err != nil {
			return err
		}
		if err := r.save("igdb/testdata/v4/"+endpoint, body); err != nil {
			return err
		}
	}
	return nil
}

func split(s string) []string {
	var out []string
	for _, f := range strings.Split(s, ",") {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}

type recorder struct {
	client    *http.Client
	out       string
	log       io.Writer
	tmdbURL   string
	tmdbToken string
	igdbURL   string
	clientID  string
	igdbToken string
	igdbLast  time.Time
}

func (r *recorder) movie(id string) error {
	if _, err := r.tmdb("/3/movie/" + id); err != nil {
		return err
	}
	_, err := r.tmdb("/3/movie/" + id + "/release_dates")
	return err
}

func (r *recorder) series(id string, networks map[int]bool) error {
	body, err := r.tmdb("/3/tv/" + id)
	if err != nil {
		return err
	}
	var details struct {
		Seasons []struct {
			SeasonNumber int `json:"season_number"`
		} `json:"seasons"`
		Networks []struct {
			ID int `json:"id"`
		} `json:"networks"`
	}
	if err := json.Unmarshal(body, &details); err != nil {
		return fmt.Errorf("decode tv %s: %w", id, err)
	}
	if _, err := r.tmdb("/3/tv/" + id + "/external_ids"); err != nil {
		return err
	}
	for _, s := range details.Seasons {
		if _, err := r.tmdb("/3/tv/" + id + "/season/" + strconv.Itoa(s.SeasonNumber)); err != nil {
			return err
		}
	}
	for _, n := range details.Networks {
		if networks[n.ID] {
			continue
		}
		networks[n.ID] = true
		if _, err := r.tmdb("/3/network/" + strconv.Itoa(n.ID)); err != nil {
			return err
		}
	}
	return nil
}

func (r *recorder) game(slug string) error {
	if strings.Contains(slug, `"`) {
		return fmt.Errorf("invalid game slug %q", slug)
	}
	body, err := r.igdb("games", fmt.Sprintf("fields *; where slug = %q;", slug))
	if err != nil {
		return err
	}
	var found []struct {
		ID int `json:"id"`
	}
	if err := json.Unmarshal(body, &found); err != nil {
		return fmt.Errorf("decode game %s: %w", slug, err)
	}
	if len(found) != 1 {
		return fmt.Errorf("game slug %q: want 1 match, got %d", slug, len(found))
	}
	id := strconv.Itoa(found[0].ID)
	if err := r.save("igdb/testdata/v4/games/"+id, body); err != nil {
		return err
	}
	body, err = r.igdb("release_dates", "fields *; where game = "+id+"; limit 500;")
	if err != nil {
		return err
	}
	return r.save("igdb/testdata/v4/release_dates/game-"+id, body)
}

// tmdb fetches a TMDB path and saves it under tmdb/testdata at the same path.
func (r *recorder) tmdb(path string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, r.tmdbURL+path, nil)
	if err != nil {
		return nil, fmt.Errorf("tmdb %s: %w", path, err)
	}
	req.Header.Set("Authorization", "Bearer "+r.tmdbToken)
	req.Header.Set("Accept", "application/json")
	body, err := r.do(req, "tmdb "+path)
	if err != nil {
		return nil, err
	}
	return body, r.save("tmdb/testdata"+path, body)
}

func (r *recorder) igdbLogin(tokenURL, secret string) error {
	resp, err := r.client.PostForm(tokenURL, url.Values{
		"client_id":     {r.clientID},
		"client_secret": {secret},
		"grant_type":    {"client_credentials"},
	})
	if err != nil {
		return fmt.Errorf("twitch token: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("twitch token: %s", resp.Status)
	}
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil || tok.AccessToken == "" {
		return fmt.Errorf("twitch token: no access_token in response")
	}
	r.igdbToken = tok.AccessToken
	return nil
}

func (r *recorder) igdb(endpoint, query string) ([]byte, error) {
	if wait := time.Until(r.igdbLast.Add(igdbInterval)); wait > 0 {
		time.Sleep(wait)
	}
	r.igdbLast = time.Now()
	req, err := http.NewRequest(http.MethodPost, r.igdbURL+"/"+endpoint, strings.NewReader(query))
	if err != nil {
		return nil, fmt.Errorf("igdb %s: %w", endpoint, err)
	}
	req.Header.Set("Client-ID", r.clientID)
	req.Header.Set("Authorization", "Bearer "+r.igdbToken)
	req.Header.Set("Accept", "application/json")
	return r.do(req, "igdb "+endpoint+" "+query)
}

func (r *recorder) do(req *http.Request, what string) ([]byte, error) {
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s: %s", what, resp.Status, body)
	}
	return body, nil
}

func (r *recorder) save(rel string, body []byte) error {
	var buf bytes.Buffer
	if err := json.Indent(&buf, body, "", "  "); err != nil {
		return fmt.Errorf("%s: response is not JSON: %w", rel, err)
	}
	buf.WriteByte('\n')
	path := filepath.Join(r.out, filepath.FromSlash(rel)+".json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("save %s: %w", rel, err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("save %s: %w", rel, err)
	}
	fmt.Fprintln(r.log, "wrote", path)
	return nil
}
