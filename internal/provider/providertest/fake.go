// Package providertest has a fake Provider for app tests.
package providertest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"hyper/internal/provider"
)

// Fake serves Items set by the test. Search matches query substrings of Item names; Fetch returns the Item by ProviderID.
type Fake struct {
	mu      sync.Mutex
	items   []provider.Item
	err     error
	fetches map[string]int
	skipped map[string][]int
	texts   map[[2]string]provider.Item
	lists   map[[2]string][]string

	delay              time.Duration
	inFlight, maxFetch int
	untranslated       bool
}

// SetUntranslated makes the fake report that its text is the same in every Language.
func (f *Fake) SetUntranslated() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.untranslated = true
}

func (f *Fake) Translates() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return !f.untranslated
}

func (f *Fake) Name() string { return "fake" }

// GameRegion maps the few Regions tests use to IGDB-style region names.
func (f *Fake) GameRegion(country string) string {
	return map[string]string{"US": "north_america", "DE": "europe", "GB": "europe", "JP": "japan"}[country]
}

// Add stores full Items, replacing any with the same ProviderID; Search returns them shallow.
func (f *Fake) Add(items ...provider.Item) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, it := range items {
		f.items = slices.DeleteFunc(f.items, func(old provider.Item) bool { return old.ProviderID == it.ProviderID })
		f.items = append(f.items, it)
	}
}

// Translate sets the text an Item has in lang: Name, Summary, Tagline, Genres and Keywords of text replace the Item's, empty ones included.
func (f *Fake) Translate(providerID, lang string, text provider.Item) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.texts == nil {
		f.texts = map[[2]string]provider.Item{}
	}
	f.texts[[2]string{providerID, lang}] = text
}

func (f *Fake) in(it provider.Item, lang string) provider.Item {
	if t, ok := f.texts[[2]string{it.ProviderID, lang}]; ok {
		it.Name, it.Summary, it.Tagline, it.Genres, it.Keywords = t.Name, t.Summary, t.Tagline, t.Genres, t.Keywords
	}
	return it
}

// Remove drops an Item, so Fetch returns ErrNotFound for it.
func (f *Fake) Remove(providerID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.items = slices.DeleteFunc(f.items, func(it provider.Item) bool { return it.ProviderID == providerID })
}

// SetErr makes every call fail with err, or succeed again with nil.
func (f *Fake) SetErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

// Fetches counts Fetch calls for providerID.
func (f *Fake) Fetches(providerID string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.fetches[providerID]
}

// Skipped is the seasons the last fetch of providerID left out.
func (f *Fake) Skipped(providerID string) []int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.skipped[providerID]
}

func (f *Fake) Search(_ context.Context, query, lang string) ([]provider.Item, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	var out []provider.Item
	for _, it := range f.items {
		it = f.in(it, lang)
		if strings.Contains(strings.ToLower(it.Name), strings.ToLower(query)) {
			it.Releases, it.Details, it.Tagline, it.Genres, it.Keywords, it.Related = nil, provider.Details{}, "", nil, nil, nil
			out = append(out, it)
		}
	}
	return out, nil
}

func (f *Fake) Fetch(ctx context.Context, providerID, lang string) (provider.Item, error) {
	return f.FetchSeries(ctx, providerID, lang, nil)
}

// SetFetchDelay makes every Fetch take d, so overlapping fetches show in MaxConcurrentFetches.
func (f *Fake) SetFetchDelay(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delay = d
}

// MaxConcurrentFetches is the most Fetch calls that ran at once.
func (f *Fake) MaxConcurrentFetches() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.maxFetch
}

func (f *Fake) FetchSeries(_ context.Context, providerID, lang string, skip []int) (provider.Item, error) {
	f.mu.Lock()
	f.inFlight++
	f.maxFetch = max(f.maxFetch, f.inFlight)
	delay := f.delay
	f.mu.Unlock()
	time.Sleep(delay)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inFlight--
	if f.fetches == nil {
		f.fetches, f.skipped = map[string]int{}, map[string][]int{}
	}
	f.fetches[providerID]++
	f.skipped[providerID] = skip
	if f.err != nil {
		return provider.Item{}, f.err
	}
	for _, it := range f.items {
		if it.ProviderID == providerID {
			it.Releases = slices.DeleteFunc(slices.Clone(it.Releases), func(r provider.Release) bool {
				return r.Episode != 0 && slices.Contains(skip, r.Season)
			})
			return f.in(it, lang), nil
		}
	}
	return provider.Item{}, fmt.Errorf("fake %s: %w", providerID, provider.ErrNotFound)
}

// SetList sets the Items a Discover list of one media type holds, in order; List of an unset list is ErrUnsupported.
func (f *Fake) SetList(list, mediaType string, providerIDs ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.lists == nil {
		f.lists = map[[2]string][]string{}
	}
	f.lists[[2]string{list, mediaType}] = providerIDs
}

func (f *Fake) List(_ context.Context, list, mediaType, lang string) ([]provider.Item, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	ids, ok := f.lists[[2]string{list, mediaType}]
	if !ok {
		return nil, errors.ErrUnsupported
	}
	var out []provider.Item
	for _, id := range ids {
		for _, it := range f.items {
			if it.ProviderID == id {
				it = f.in(it, lang)
				it.Releases, it.Details, it.Tagline, it.Genres, it.Keywords = nil, provider.Details{}, "", nil, nil
				out = append(out, it)
			}
		}
	}
	return out, nil
}
