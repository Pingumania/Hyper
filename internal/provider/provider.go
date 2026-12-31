// Package provider defines the Provider interface and the normalized types every provider adapter returns.
package provider

import (
	"context"
	"errors"
)

// Media types.
const (
	Movie  = "movie"
	Series = "series"
	Game   = "game"
)

// Release types of movie Releases.
const (
	Theatrical = "theatrical"
	Digital    = "digital"
	Physical   = "physical"
)

// Date precisions.
const (
	Day     = "day"
	Month   = "month"
	Quarter = "quarter"
	Year    = "year"
	TBA     = "tba"
)

// Series statuses; empty means unknown.
const (
	Returning = "returning"
	Ended     = "ended"
)

// ErrNotFound means the provider does not have the requested Item.
var ErrNotFound = errors.New("not found at provider")

// Provider is one source of Items. Adapters translate provider JSON into these types and nothing else sees it.
type Provider interface {
	// Name is the stable key stored in items.provider.
	Name() string
	// Search returns shallow Items: no Releases, no Details.
	Search(ctx context.Context, query, lang string) ([]Item, error)
	// Fetch returns the full Item with its Releases and Details.
	Fetch(ctx context.Context, providerID, lang string) (Item, error)
	// List returns a Discover list (upcoming, popular, trending) of one media type as shallow Items.
	List(ctx context.Context, list, mediaType, lang string) ([]Item, error)
}

// SeriesFetcher is a Provider that can fetch a series without re-fetching some of its seasons.
type SeriesFetcher interface {
	// FetchSeries is Fetch, except the returned Item has no Releases for the seasons in skip.
	FetchSeries(ctx context.Context, providerID, lang string, skip []int) (Item, error)
}

// Translator is a Provider that says whether its text differs by Language; one that is not a Translator is assumed to translate.
type Translator interface {
	Translates() bool
}

// GameRegioner is a Provider whose game Releases carry its own region names.
type GameRegioner interface {
	// GameRegion is the provider's region for a Region (country code), "" when only worldwide Releases apply.
	GameRegion(country string) string
}

type Item struct {
	// ProviderID is unique within one provider across all its media types.
	ProviderID   string
	MediaType    string
	Name         string
	OriginalName string
	OriginalLang string
	Summary      string
	Tagline      string
	// Genres are known for most shallow Items too.
	Genres   []string
	Keywords []string
	// Platforms are a game's platforms, known for shallow Items too.
	Platforms []Platform
	// Cover is an absolute image URL, empty when the provider has none.
	Cover string
	// Date and Precision are the provider's own headline date, used until Releases are fetched; Date is empty when unknown.
	Date      string
	Precision string
	// Popularity orders search results; it is comparable only within one provider.
	Popularity float64
	// SeriesStatus is Returning or Ended for a series, empty when unknown or not a series.
	SeriesStatus string
	// AirZone (IANA name) and AirClock (HH:MM) are a series' Air time, empty when unknown, so its episodes stay on the provider's day.
	AirZone  string
	AirClock string
	Releases []Release
	Details  Details
	// Related are shallow Items linked to this one, in display order.
	Related []Related
}

// Platform is a game platform: the provider's stable ID and the display name.
type Platform struct {
	ID   string
	Name string
}

// Relations of a Related Item.
const (
	Franchise = "franchise"
	Sequel    = "sequel"
	Prequel   = "prequel"
	DLC       = "dlc"
	Expansion = "expansion"
	Remake    = "remake"
	Remaster  = "remaster"
	Port      = "port"
	Similar   = "similar"
)

// Related is a shallow Item and how it relates to the Item that lists it.
type Related struct {
	Relation string
	Item     Item
}

// Release is one dated event: a movie Release keyed by Country and ReleaseType, a game Release keyed by Platform and Region (an IGDB region name), or an episode keyed by Season and Episode. Date is YYYY-MM-DD, empty when TBA.
type Release struct {
	Country     string
	ReleaseType string
	// Platform is the provider's stable platform ID; PlatformName is its display name, Platform when empty.
	Platform     string
	PlatformName string
	Region       string
	Season       int
	Episode      int
	// Name is the episode's name as the provider gives it in the instance Language; it is not translated.
	Name      string
	Date      string
	Precision string
}

// Details is Hyper's display-only document for an Item (ADR 0003), stored once as JSON; text that differs by Language belongs on Item.
type Details struct {
	// Runtime is minutes: a movie's length or a series' episode length.
	Runtime      int           `json:"runtime,omitempty"`
	TimeToBeat   *TimeToBeat   `json:"timeToBeat,omitempty"`
	Themes       []string      `json:"themes,omitempty"`
	AgeRatings   []AgeRating   `json:"ageRatings,omitempty"`
	GameModes    []string      `json:"gameModes,omitempty"`
	Perspectives []string      `json:"perspectives,omitempty"`
	Multiplayer  []Multiplayer `json:"multiplayer,omitempty"`
	// Languages are English language names: spoken in a movie or series, supported by a game.
	Languages   []string `json:"languages,omitempty"`
	Engines     []string `json:"engines,omitempty"`
	Cast        []Credit `json:"cast,omitempty"`
	Crew        []Credit `json:"crew,omitempty"`
	Creators    []string `json:"creators,omitempty"`
	Developers  []string `json:"developers,omitempty"`
	Publishers  []string `json:"publishers,omitempty"`
	Studios     []string `json:"studios,omitempty"`
	Networks    []string `json:"networks,omitempty"`
	Videos      []Video  `json:"videos,omitempty"`
	Screenshots []string `json:"screenshots,omitempty"`
	Artwork     []string `json:"artwork,omitempty"`
	Ratings     []Rating `json:"ratings,omitempty"`
	Links       []Link   `json:"links,omitempty"`
}

// TimeToBeat is in seconds.
type TimeToBeat struct {
	Hastily    int `json:"hastily,omitempty"`
	Normally   int `json:"normally,omitempty"`
	Completely int `json:"completely,omitempty"`
}

// AgeRating is a rating by one system: a country code for movies and series, a rating board such as PEGI for games.
type AgeRating struct {
	System string `json:"system"`
	Rating string `json:"rating"`
}

// Multiplayer is a game's multiplayer support on one platform; the Max fields are player counts.
type Multiplayer struct {
	Platform       string `json:"platform,omitempty"`
	OnlineMax      int    `json:"onlineMax,omitempty"`
	OfflineMax     int    `json:"offlineMax,omitempty"`
	OnlineCoopMax  int    `json:"onlineCoopMax,omitempty"`
	OfflineCoopMax int    `json:"offlineCoopMax,omitempty"`
	OnlineCoop     bool   `json:"onlineCoop,omitempty"`
	OfflineCoop    bool   `json:"offlineCoop,omitempty"`
	LANCoop        bool   `json:"lanCoop,omitempty"`
	Splitscreen    bool   `json:"splitscreen,omitempty"`
	DropIn         bool   `json:"dropIn,omitempty"`
}

// Credit is a person and their role: the character for cast, the job for crew. Image is a photo URL of the person, empty when the provider has none.
type Credit struct {
	Name  string `json:"name"`
	Role  string `json:"role,omitempty"`
	Image string `json:"image,omitempty"`
}

// Video is a trailer or other video; Type is the provider's kind, such as Trailer or Teaser. Thumbnail is an image URL, empty when the host offers none without an API call.
type Video struct {
	Name      string `json:"name"`
	Type      string `json:"type,omitempty"`
	URL       string `json:"url"`
	Thumbnail string `json:"thumbnail,omitempty"`
}

// Rating is a provider score from 0 to 100 and how many votes it has.
type Rating struct {
	Source string  `json:"source"`
	Score  float64 `json:"score"`
	Count  int     `json:"count,omitempty"`
}

// Link is an external page such as IMDb, the official site or a store.
type Link struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
