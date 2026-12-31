// Package tmdb is the TMDB adapter of the Provider interface.
package tmdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"hyper/internal/provider"

	"golang.org/x/time/rate"
)

const (
	BaseURL  = "https://api.themoviedb.org"
	imageURL = "https://image.tmdb.org/t/p/original"
	// Twice the widest cover the UI shows (250 px), for high-density screens.
	coverURL = "https://image.tmdb.org/t/p/w500"
	// TMDB's next profile size after w185; sharp for cast photos up to about 200 px wide on high-density screens.
	photoURL = "https://image.tmdb.org/t/p/h632"
)

// Client calls TMDB v3 with the API Read Access Token as a Bearer header, so the token never appears in URLs or url.Error text.
type Client struct {
	BaseURL string
	Token   func(context.Context) (string, error)
	// HTTP defaults to http.DefaultClient.
	HTTP *http.Client
	// Limit spaces requests; nil means 40 per second, under TMDB's limit of about 50.
	Limit *rate.Limiter
	// Now dates the upcoming lists.
	Now func() time.Time

	once sync.Once
	// genres caches genre names as map[int]string by media type and Language; the provider's lists hardly ever change.
	genres sync.Map
}

func (c *Client) Name() string { return "tmdb" }

func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	c.once.Do(func() {
		if c.Limit == nil {
			c.Limit = rate.NewLimiter(40, 1)
		}
	})
	if err := c.Limit.Wait(ctx); err != nil {
		return fmt.Errorf("tmdb %s: %w", path, err)
	}
	token, err := c.Token(ctx)
	if err != nil {
		return fmt.Errorf("tmdb token: %w", err)
	}
	if token == "" {
		return errors.New("tmdb: setting tmdb_api_key is empty")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path+"?"+query.Encode(), nil)
	if err != nil {
		return fmt.Errorf("tmdb %s: %w", path, err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	res, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("tmdb %s: %w", path, err)
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotFound:
		return fmt.Errorf("tmdb %s: %w", path, provider.ErrNotFound)
	case res.StatusCode != http.StatusOK:
		return fmt.Errorf("tmdb %s: status %d", path, res.StatusCode)
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		return fmt.Errorf("tmdb %s: decode: %w", path, err)
	}
	return nil
}

// listed is what only search and list entries carry: genres by ID, not by name.
type listed struct {
	GenreIDs []int `json:"genre_ids"`
}

func (l listed) genreNames(names map[int]string) []string {
	var out []string
	for _, id := range l.GenreIDs {
		if n, ok := names[id]; ok {
			out = append(out, n)
		}
	}
	return out
}

// genreMap names the genres of a media type in lang. Without it Items only lack their genres, so a failure is logged and tried again next time.
func (c *Client) genreMap(ctx context.Context, mediaType, lang string) map[int]string {
	key := [2]string{mediaType, lang}
	if names, ok := c.genres.Load(key); ok {
		return names.(map[int]string)
	}
	path := "/3/genre/movie/list"
	if mediaType == provider.Series {
		path = "/3/genre/tv/list"
	}
	var res struct {
		Genres []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"genres"`
	}
	if err := c.get(ctx, path, url.Values{"language": {lang}}, &res); err != nil {
		slog.Warn("tmdb genres", "type", mediaType, "lang", lang, "err", err)
		return nil
	}
	names := map[int]string{}
	for _, g := range res.Genres {
		names[g.ID] = g.Name
	}
	c.genres.Store(key, names)
	return names
}

type movie struct {
	ID            int     `json:"id"`
	Title         string  `json:"title"`
	OriginalTitle string  `json:"original_title"`
	OriginalLang  string  `json:"original_language"`
	Overview      string  `json:"overview"`
	Tagline       string  `json:"tagline"`
	PosterPath    string  `json:"poster_path"`
	ReleaseDate   string  `json:"release_date"`
	Runtime       int     `json:"runtime"`
	Popularity    float64 `json:"popularity"`
	Genres        []named `json:"genres"`
	ImdbID        string  `json:"imdb_id"`
	Collection    *struct {
		ID int `json:"id"`
	} `json:"belongs_to_collection"`
	Similar struct {
		Results []movie `json:"results"`
	} `json:"similar"`
	listed
	extras
}

func (m movie) item() provider.Item {
	it := provider.Item{
		ProviderID:   "movie/" + strconv.Itoa(m.ID),
		MediaType:    provider.Movie,
		Name:         m.Title,
		OriginalName: m.OriginalTitle,
		OriginalLang: m.OriginalLang,
		Summary:      m.Overview,
		Tagline:      m.Tagline,
		Date:         m.ReleaseDate,
		Precision:    provider.Day,
		Popularity:   m.Popularity,
	}
	if m.PosterPath != "" {
		it.Cover = coverURL + m.PosterPath
	}
	if it.Date == "" {
		it.Precision = provider.TBA
	}
	return it
}

func (c *Client) Search(ctx context.Context, query, lang string) ([]provider.Item, error) {
	var res struct {
		Results []json.RawMessage `json:"results"`
	}
	if err := c.get(ctx, "/3/search/multi", url.Values{"query": {query}, "language": {lang}}, &res); err != nil {
		return nil, err
	}
	var items []provider.Item
	for _, raw := range res.Results {
		var kind struct {
			MediaType string `json:"media_type"`
		}
		if err := json.Unmarshal(raw, &kind); err != nil {
			return nil, fmt.Errorf("tmdb search: decode: %w", err)
		}
		var err error
		switch kind.MediaType {
		case "movie":
			var m movie
			err = json.Unmarshal(raw, &m)
			it := m.item()
			it.Genres = m.genreNames(c.genreMap(ctx, provider.Movie, lang))
			items = append(items, it)
		case "tv":
			var s series
			err = json.Unmarshal(raw, &s)
			it := s.item()
			it.Genres = s.genreNames(c.genreMap(ctx, provider.Series, lang))
			items = append(items, it)
		}
		if err != nil {
			return nil, fmt.Errorf("tmdb search: decode: %w", err)
		}
	}
	return items, nil
}

func (c *Client) Fetch(ctx context.Context, providerID, lang string) (provider.Item, error) {
	if strings.HasPrefix(providerID, "tv/") {
		return c.FetchSeries(ctx, providerID, lang, nil)
	}
	id, ok := strings.CutPrefix(providerID, "movie/")
	if !ok {
		return provider.Item{}, fmt.Errorf("tmdb fetch %q: %w", providerID, provider.ErrNotFound)
	}
	var m movie
	if err := c.get(ctx, "/3/movie/"+id, detailQuery(lang, appended), &m); err != nil {
		return provider.Item{}, err
	}
	var rd releaseDates
	if err := c.get(ctx, "/3/movie/"+id+"/release_dates", url.Values{}, &rd); err != nil {
		return provider.Item{}, err
	}
	related, err := c.collection(ctx, m, lang)
	if err != nil {
		return provider.Item{}, err
	}
	it := m.item()
	it.Releases = rd.releases()
	for _, g := range m.Genres {
		it.Genres = append(it.Genres, g.Name)
	}
	it.Keywords = m.keywords()
	it.Details = m.details(providerID, m.ImdbID)
	it.Details.Runtime = m.Runtime
	it.Details.AgeRatings = rd.ageRatings()
	for _, s := range m.Similar.Results {
		related = append(related, provider.Related{Relation: provider.Similar, Item: s.item()})
	}
	it.Related = related
	return it, nil
}

// detailQuery asks for text in lang, the appended sub-requests, and backdrops without text in them.
func detailQuery(lang, appended string) url.Values {
	return url.Values{"language": {lang}, "append_to_response": {appended}, "include_image_language": {"null"}}
}

// listPaths maps a Discover list and media type to its TMDB endpoint; List limits the upcoming ones to future dates.
var listPaths = map[[2]string]string{
	{"upcoming", provider.Movie}:  "/3/discover/movie",
	{"popular", provider.Movie}:   "/3/movie/popular",
	{"trending", provider.Movie}:  "/3/trending/movie/week",
	{"upcoming", provider.Series}: "/3/discover/tv",
	{"popular", provider.Series}:  "/3/tv/popular",
	{"trending", provider.Series}: "/3/trending/tv/week",
}

// listPages is how many pages of 20 Items a Discover list holds.
const listPages = 3

// minUpcomingPopularity is the TMDB popularity below which an upcoming Item is too obscure to list; well-known titles a year away score 4 to 30.
const minUpcomingPopularity = 3

// List returns the first listPages pages of a Discover list; upcoming = first released or aired after today, by popularity, without obscure Items and those that have no cover.
func (c *Client) List(ctx context.Context, list, mediaType, lang string) ([]provider.Item, error) {
	path, ok := listPaths[[2]string{list, mediaType}]
	if !ok {
		return nil, fmt.Errorf("tmdb list %s %s: %w", list, mediaType, errors.ErrUnsupported)
	}
	query, dateField := url.Values{"language": {lang}}, "primary_release_date"
	if mediaType == provider.Series {
		dateField = "first_air_date"
	}
	if list == "upcoming" {
		query.Set(dateField+".gte", c.Now().AddDate(0, 0, 1).Format(time.DateOnly))
		query.Set("sort_by", "popularity.desc")
	}
	fetch := listItems[movie]
	if mediaType == provider.Series {
		fetch = listItems[series]
	}
	items, err := fetch(ctx, c, path, query, c.genreMap(ctx, mediaType, lang))
	if list == "upcoming" {
		items = slices.DeleteFunc(items, func(it provider.Item) bool { return it.Cover == "" || it.Popularity < minUpcomingPopularity })
	}
	return items, err
}

func listItems[T interface {
	item() provider.Item
	genreNames(map[int]string) []string
}](ctx context.Context, c *Client, path string, query url.Values, genres map[int]string) ([]provider.Item, error) {
	var items []provider.Item
	// Entries can move to the next page between two requests.
	seen := map[string]bool{}
	for page := 1; page <= listPages; page++ {
		var res struct {
			Results    []T
			TotalPages int `json:"total_pages"`
		}
		query.Set("page", strconv.Itoa(page))
		if err := c.get(ctx, path, query, &res); err != nil {
			return nil, err
		}
		for _, r := range res.Results {
			if it := r.item(); !seen[it.ProviderID] {
				seen[it.ProviderID] = true
				it.Genres = r.genreNames(genres)
				items = append(items, it)
			}
		}
		if page >= res.TotalPages {
			break
		}
	}
	return items, nil
}

type releaseDates struct {
	Results []struct {
		Country string `json:"iso_3166_1"`
		Dates   []struct {
			Date          string `json:"release_date"`
			Type          int    `json:"type"`
			Certification string `json:"certification"`
		} `json:"release_dates"`
	} `json:"results"`
}

// TMDB release types; 1 premiere and 6 TV are not Releases.
var releaseTypes = map[int]string{2: provider.Theatrical, 3: provider.Theatrical, 4: provider.Digital, 5: provider.Physical}

// releases keeps the earliest date per (country, Release type), taking the day from the YYYY-MM-DD prefix without time-zone conversion.
func (rd releaseDates) releases() []provider.Release {
	var out []provider.Release
	for _, c := range rd.Results {
		idx := map[string]int{}
		for _, d := range c.Dates {
			typ, ok := releaseTypes[d.Type]
			if !ok || len(d.Date) < 10 {
				continue
			}
			day := d.Date[:10]
			if i, seen := idx[typ]; seen {
				out[i].Date = min(out[i].Date, day)
				continue
			}
			idx[typ] = len(out)
			out = append(out, provider.Release{Country: c.Country, ReleaseType: typ, Date: day, Precision: provider.Day})
		}
	}
	return out
}
