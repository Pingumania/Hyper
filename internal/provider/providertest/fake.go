// Package providertest has a fake Provider for app tests.
package providertest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"hyper/internal/provider"
)

// Fake serves Items set by the test. Search matches query substrings of Item names; Fetch returns the Item by ProviderID.
type Fake struct {
	mu      sync.Mutex
	items   []provider.Item
	err     error
	fetches map[string]int
	skipped map[string][]int
}

func (f *Fake) Name() string { return "fake" }

// Add stores full Items, replacing any with the same ProviderID; Search returns them shallow.
func (f *Fake) Add(items ...provider.Item) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, it := range items {
		f.items = slices.DeleteFunc(f.items, func(old provider.Item) bool { return old.ProviderID == it.ProviderID })
		f.items = append(f.items, it)
	}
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

func (f *Fake) Search(_ context.Context, query, _ string) ([]provider.Item, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	var out []provider.Item
	for _, it := range f.items {
		if strings.Contains(strings.ToLower(it.Name), strings.ToLower(query)) {
			it.Releases, it.Details, it.Tagline = nil, provider.Details{}, ""
			out = append(out, it)
		}
	}
	return out, nil
}

func (f *Fake) Fetch(ctx context.Context, providerID, lang string) (provider.Item, error) {
	return f.FetchSeries(ctx, providerID, lang, nil)
}

func (f *Fake) FetchSeries(_ context.Context, providerID, _ string, skip []int) (provider.Item, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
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
			return it, nil
		}
	}
	return provider.Item{}, fmt.Errorf("fake %s: %w", providerID, provider.ErrNotFound)
}

func (f *Fake) List(context.Context, string, string, string) ([]provider.Item, error) {
	return nil, errors.ErrUnsupported
}
