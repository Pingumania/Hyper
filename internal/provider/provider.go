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

type Item struct {
	// ProviderID is unique within one provider across all its media types.
	ProviderID   string
	MediaType    string
	Name         string
	OriginalName string
	OriginalLang string
	Summary      string
	Tagline      string
	// Cover is an absolute image URL, empty when the provider has none.
	Cover string
	// Date and Precision are the provider's own headline date, used until Releases are fetched; Date is empty when unknown.
	Date      string
	Precision string
	// Popularity orders search results; it is comparable only within one provider.
	Popularity float64
	Releases   []Release
	Details    Details
}

// Release is one dated event: a movie Release keyed by Country and ReleaseType, or a game Release keyed by Platform and Region (an IGDB region name). Date is YYYY-MM-DD, empty when TBA.
type Release struct {
	Country     string
	ReleaseType string
	Platform    string
	Region      string
	Date        string
	Precision   string
}

// Details is Hyper's display-only document for an Item (ADR 0003), stored as JSON per Item and Language.
type Details struct {
	Genres  []string `json:"genres,omitempty"`
	Runtime int      `json:"runtime,omitempty"`
}
