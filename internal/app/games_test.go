package app_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"hyper/internal/apptest"
	"hyper/internal/httpapi"
	"hyper/internal/provider"
)

var hollow = provider.Item{
	ProviderID: "1234", MediaType: provider.Game, Name: "Hollow Game", OriginalName: "Hollow Game",
	Summary: "A game.", Date: "2025-09-01", Precision: provider.Day,
	Releases: []provider.Release{
		{Platform: "PC", Region: "europe", Date: "2025-11-14", Precision: provider.Day},
		{Platform: "PC", Region: "worldwide", Date: "2025-11-10", Precision: provider.Day},
		{Platform: "PC", Region: "north_america", Date: "2025-11-07", Precision: provider.Day},
		{Platform: "PlayStation 5", Region: "worldwide", Precision: provider.TBA},
		{Platform: "Nintendo Switch", Region: "north_america", Date: "2025-12-01", Precision: provider.Month},
		{Platform: "Nintendo Switch", Region: "japan", Date: "2025-09-01", Precision: provider.Day},
	},
}

func gameReleases(t *testing.T, a *apptest.App, c *http.Cookie, path, region string) httpapi.ItemDetail {
	t.Helper()
	if res := a.Do(t, "PATCH", "/api/me", map[string]string{"region": region}, c); res.Code != http.StatusOK {
		t.Fatalf("region %s: status %d", region, res.Code)
	}
	return decode[httpapi.ItemDetail](t, a.Do(t, "GET", path, nil, c))
}

func TestGameShowsOneReleasePerPlatformForRegion(t *testing.T) {
	a := apptest.New(t)
	a.Provider.Add(hollow)
	c := a.LoginAdmin(t)
	s := search(t, a, c, "hollow")
	if len(s) != 1 || s[0].MediaType != "game" {
		t.Fatalf("search %+v", s)
	}
	path := fmt.Sprintf("/api/items/%d", s[0].ID)

	cases := map[string][]httpapi.Release{
		// Mapped region first.
		"DE": {
			{Platform: "Nintendo Switch", Region: "japan", Date: "2025-09-01", Precision: "day"},
			{Platform: "PC", Region: "europe", Date: "2025-11-14", Precision: "day"},
			{Platform: "PlayStation 5", Region: "worldwide", Precision: "tba"},
		},
		"US": {
			{Platform: "PC", Region: "north_america", Date: "2025-11-07", Precision: "day"},
			{Platform: "Nintendo Switch", Region: "north_america", Date: "2025-12-01", Precision: "month"},
			{Platform: "PlayStation 5", Region: "worldwide", Precision: "tba"},
		},
		// Unmapped country: worldwide, else earliest.
		"ZA": {
			{Platform: "Nintendo Switch", Region: "japan", Date: "2025-09-01", Precision: "day"},
			{Platform: "PC", Region: "worldwide", Date: "2025-11-10", Precision: "day"},
			{Platform: "PlayStation 5", Region: "worldwide", Precision: "tba"},
		},
	}
	for region, want := range cases {
		d := gameReleases(t, a, c, path, region)
		if !slices.Equal(d.Releases, want) {
			t.Errorf("%s: releases %+v", region, d.Releases)
		}
		// Primary release date for games: earliest on any platform, whatever the Region.
		if d.PrimaryReleaseDate != "2025-09-01" || d.PrimaryReleasePrecision != "day" {
			t.Errorf("%s: primary %q %q", region, d.PrimaryReleaseDate, d.PrimaryReleasePrecision)
		}
	}
}

func TestTrackGame(t *testing.T) {
	a := apptest.New(t)
	a.Provider.Add(hollow)
	c := a.LoginAdmin(t)
	id := search(t, a, c, "hollow")[0].ID
	if res := a.Do(t, "PUT", fmt.Sprintf("/api/library/%d", id), struct{}{}, c); res.Code != http.StatusNoContent {
		t.Fatalf("track: status %d: %s", res.Code, res.Body)
	}
	lib := decode[[]httpapi.ItemSummary](t, a.Do(t, "GET", "/api/library", nil, c))
	if len(lib) != 1 || lib[0].MediaType != "game" || lib[0].PrimaryReleaseDate != "2025-09-01" {
		t.Fatalf("library %+v", lib)
	}
}
