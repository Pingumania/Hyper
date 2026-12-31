// Package igdb is the IGDB adapter of the Provider interface.
package igdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"

	"hyper/internal/provider"
)

const (
	BaseURL  = "https://api.igdb.com/v4"
	TokenURL = "https://id.twitch.tv/oauth2/token"
	// interval keeps requests under IGDB's limit of 4 per second.
	interval = 250 * time.Millisecond
)

// Client calls IGDB v4 with a Twitch client-credentials token; the client secret travels only in the token request body.
type Client struct {
	BaseURL  string
	TokenURL string
	// Credentials returns the Twitch client ID and secret; they are read on every call so settings changes apply live.
	Credentials func(context.Context) (id, secret string, err error)
	// HTTP defaults to http.DefaultClient.
	HTTP *http.Client
	// Interval is the minimum gap between request starts; zero means 250 ms.
	Interval time.Duration
	// Now dates the upcoming and trending lists.
	Now func() time.Time

	once   sync.Once
	slot   chan struct{}
	mu     sync.Mutex
	tokKey string
	tokens oauth2.TokenSource
}

func (c *Client) Name() string { return "igdb" }

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

// wait lets one request start per interval.
func (c *Client) wait(ctx context.Context) error {
	c.once.Do(func() { c.slot = make(chan struct{}, 1) })
	select {
	case c.slot <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	iv := c.Interval
	if iv == 0 {
		iv = interval
	}
	time.AfterFunc(iv, func() { <-c.slot })
	return nil
}

// token reuses the cached token until it expires or the credentials change.
func (c *Client) token(ctx context.Context) (id, token string, err error) {
	id, secret, err := c.Credentials(ctx)
	if err != nil {
		return "", "", fmt.Errorf("igdb credentials: %w", err)
	}
	if id == "" || secret == "" {
		return "", "", errors.New("igdb: settings igdb_client_id and igdb_client_secret must be set")
	}
	c.mu.Lock()
	if key := id + "\x00" + secret; key != c.tokKey {
		cfg := clientcredentials.Config{ClientID: id, ClientSecret: secret, TokenURL: c.TokenURL, AuthStyle: oauth2.AuthStyleInParams}
		c.tokKey, c.tokens = key, cfg.TokenSource(context.WithValue(context.Background(), oauth2.HTTPClient, c.httpClient()))
	}
	ts := c.tokens
	c.mu.Unlock()
	tok, err := ts.Token()
	if err != nil {
		return "", "", fmt.Errorf("igdb token: %w", err)
	}
	return id, tok.AccessToken, nil
}

func (c *Client) post(ctx context.Context, endpoint, query string, out any) error {
	id, token, err := c.token(ctx)
	if err != nil {
		return err
	}
	if err := c.wait(ctx); err != nil {
		return fmt.Errorf("igdb %s: %w", endpoint, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/"+endpoint, strings.NewReader(query))
	if err != nil {
		return fmt.Errorf("igdb %s: %w", endpoint, err)
	}
	req.Header.Set("Client-ID", id)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	res, err := c.httpClient().Do(req)
	if err != nil {
		return fmt.Errorf("igdb %s: %w", endpoint, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("igdb %s: status %d", endpoint, res.StatusCode)
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		return fmt.Errorf("igdb %s: decode: %w", endpoint, err)
	}
	return nil
}

type game struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Summary string `json:"summary"`
	// Hypes counts follows before release and TotalRatingCount ratings after, so their sum is how many people care.
	Hypes            float64           `json:"hypes"`
	TotalRatingCount float64           `json:"total_rating_count"`
	Cover            expanded[image]   `json:"cover"`
	ReleaseDates     list[releaseDate] `json:"release_dates"`
	Genres           list[named]       `json:"genres"`
	Platforms        list[struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}] `json:"platforms"`
}

// item builds the Item without its Releases; it gives rels IGDB's own platform names where the game lists them.
func (g game) item(rels []provider.Release) provider.Item {
	it := provider.Item{
		ProviderID: strconv.Itoa(g.ID), MediaType: provider.Game,
		Name: g.Name, OriginalName: g.Name, Summary: g.Summary,
		Precision: provider.TBA, Popularity: g.Hypes + g.TotalRatingCount, Genres: names(g.Genres),
	}
	if g.Cover.Ok && g.Cover.V.ImageID != "" {
		it.Cover = g.Cover.V.url("1080p")
	}
	platforms := map[string]string{}
	for _, p := range g.Platforms {
		id := strconv.Itoa(p.ID)
		platforms[id] = p.Name
		it.Platforms = append(it.Platforms, provider.Platform{ID: id, Name: p.Name})
	}
	for i, r := range rels {
		if name, ok := platforms[r.Platform]; ok {
			rels[i].PlatformName = name
		} else {
			platforms[r.Platform] = r.PlatformName
			it.Platforms = append(it.Platforms, provider.Platform{ID: r.Platform, Name: r.PlatformName})
		}
		if r.Date != "" && (it.Date == "" || r.Date < it.Date) {
			it.Date, it.Precision = r.Date, r.Precision
		}
	}
	return it
}

const releaseFields = "y,m,d,human,date_format,status,platform,release_region"

// shallowFields are the games fields of a shallow Item, its headline date taken from the expanded release dates.
var shallowFields = "fields summary," + relatedFields + ";"

// shallow posts a games query that selects shallowFields and returns shallow Items.
func (c *Client) shallow(ctx context.Context, query string) ([]provider.Item, error) {
	var res []game
	if err := c.post(ctx, "games", query, &res); err != nil {
		return nil, err
	}
	items := make([]provider.Item, len(res))
	for i, g := range res {
		items[i] = g.item(releases(g.ReleaseDates))
	}
	return items, nil
}

func (c *Client) Search(ctx context.Context, query, lang string) ([]provider.Item, error) {
	return c.shallow(ctx, fmt.Sprintf("search %s; %s limit 20;", strconv.Quote(query), shallowFields))
}

func (c *Client) Fetch(ctx context.Context, providerID, lang string) (provider.Item, error) {
	id, err := strconv.Atoi(providerID)
	if err != nil {
		return provider.Item{}, fmt.Errorf("igdb fetch %q: %w", providerID, provider.ErrNotFound)
	}
	var games []gameDetails
	if err := c.post(ctx, "games", fmt.Sprintf("fields *,%s; where id = %d;", detailFields, id), &games); err != nil {
		return provider.Item{}, err
	}
	if len(games) == 0 {
		return provider.Item{}, fmt.Errorf("igdb game %d: %w", id, provider.ErrNotFound)
	}
	var rds []releaseDate
	if err := c.post(ctx, "release_dates", fmt.Sprintf("fields %s; where game = %d; limit 500;", releaseFields, id), &rds); err != nil {
		return provider.Item{}, err
	}
	ttb, err := c.timeToBeat(ctx, id)
	if err != nil {
		return provider.Item{}, err
	}
	g := games[0]
	rels := releases(rds)
	it := g.item(rels)
	it.Releases = rels
	it.Keywords = names(g.Keywords)
	it.Details = g.details()
	it.Details.TimeToBeat = ttb
	it.Related = g.related()
	return it, nil
}

// List returns 60 games: upcoming = unreleased with a cover by hypes, popular = by rating count, trending = released in the last 30 days by hypes.
func (c *Client) List(ctx context.Context, list, mediaType, lang string) ([]provider.Item, error) {
	// shortcut: game fields approximate IGDB's PopScore, switch to popularity_primitives once a response is recorded.
	if mediaType != provider.Game {
		return nil, fmt.Errorf("igdb list %s %s: %w", list, mediaType, errors.ErrUnsupported)
	}
	now := c.Now()
	var where string
	switch list {
	case "upcoming":
		where = fmt.Sprintf("where first_release_date > %d & cover != null; sort hypes desc;", now.Unix())
	case "popular":
		where = "where total_rating_count != null; sort total_rating_count desc;"
	case "trending":
		where = fmt.Sprintf("where first_release_date >= %d & first_release_date <= %d; sort hypes desc;", now.AddDate(0, 0, -30).Unix(), now.Unix())
	default:
		return nil, fmt.Errorf("igdb list %s: %w", list, errors.ErrUnsupported)
	}
	return c.shallow(ctx, shallowFields+" "+where+" limit 60;")
}
