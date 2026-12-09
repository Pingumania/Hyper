package app_test

import (
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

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

func TestGameShowsEveryReleasePerPlatformAndRegion(t *testing.T) {
	a := apptest.New(t)
	a.Provider.Add(hollow)
	c := a.LoginAdmin(t)
	s := search(t, a, c, "hollow")
	if len(s) != 1 || s[0].MediaType != "game" {
		t.Fatalf("search %+v", s)
	}
	path := fmt.Sprintf("/api/items/%d", s[0].ID)

	want := []httpapi.Release{
		{Platform: "Nintendo Switch", Region: "japan", Date: "2025-09-01", Precision: "day"},
		{Platform: "Nintendo Switch", Region: "north_america", Date: "2025-12-01", Precision: "month"},
		{Platform: "PC", Region: "north_america", Date: "2025-11-07", Precision: "day"},
		{Platform: "PC", Region: "worldwide", Date: "2025-11-10", Precision: "day"},
		{Platform: "PC", Region: "europe", Date: "2025-11-14", Precision: "day"},
		{Platform: "PlayStation 5", Region: "worldwide", Precision: "tba"},
	}
	for _, region := range []string{"DE", "US", "ZA"} {
		d := gameReleases(t, a, c, path, region)
		for i := range d.Releases {
			d.Releases[i].History = nil
		}
		if !reflect.DeepEqual(d.Releases, want) {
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
	lib := decode[httpapi.Page[httpapi.ItemSummary]](t, a.Do(t, "GET", "/api/library", nil, c)).Items
	if len(lib) != 1 || lib[0].MediaType != "game" || lib[0].PrimaryReleaseDate != "2025-09-01" {
		t.Fatalf("library %+v", lib)
	}
}

func TestSyncRecordsOneGameDateChange(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	id := trackOne(t, a, c, hollow)
	moved := hollow
	moved.Releases = slices.Clone(hollow.Releases)
	moved.Releases[0].Date = "2025-11-21" // PC europe
	a.Provider.Add(moved)
	for range 2 {
		a.Clock.Advance(time.Hour)
		if res := a.Do(t, "POST", fmt.Sprintf("/api/items/%d/refresh", id), struct{}{}, c); res.Code != http.StatusNoContent {
			t.Fatalf("refresh: status %d", res.Code)
		}
	}
	if n := a.Provider.Fetches(hollow.ProviderID); n != 3 {
		t.Fatalf("fetches = %d, want 3", n)
	}

	a.Do(t, "PATCH", "/api/me", map[string]string{"region": "DE"}, c)
	got := changes(t, a, c)
	want := httpapi.Change{Platform: "PC", Region: "europe", DateChange: httpapi.DateChange{
		OldDate: "2025-11-14", OldPrecision: "day", NewDate: "2025-11-21", NewPrecision: "day", ChangedAt: apptest.Start.Add(time.Hour).Unix()}}
	if len(got) != 1 || got[0].ItemID != id || len(got[0].Changes) != 1 || got[0].Changes[0] != want {
		t.Fatalf("changes %+v", got)
	}
	d := gameReleases(t, a, c, fmt.Sprintf("/api/items/%d", id), "DE")
	for _, r := range d.Releases {
		if n := len(r.History); (r.Platform == "PC" && r.Region == "europe") != (n == 1) {
			t.Errorf("%s %s history %+v", r.Platform, r.Region, r.History)
		}
	}
}

func TestGameReleaseKeyIsThePlatformIDNotItsName(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	game := provider.Item{ProviderID: "77", MediaType: provider.Game, Name: "Keyed", OriginalName: "Keyed", Releases: []provider.Release{
		{Platform: "6", PlatformName: "PC (Microsoft Windows)", Region: "europe", Date: "2026-06-20", Precision: provider.Day}}}
	id := trackOne(t, a, c, game)
	a.Do(t, "PATCH", "/api/me", map[string]string{"region": "DE"}, c)
	feed := newFeed(t, a, c)
	renamed := game
	renamed.Releases = []provider.Release{{Platform: "6", PlatformName: "Windows", Region: "europe", Date: "2026-06-21", Precision: provider.Day}}
	a.Provider.Add(renamed)
	a.Do(t, "POST", fmt.Sprintf("/api/items/%d/refresh", id), struct{}{}, c)

	d := decode[httpapi.ItemDetail](t, a.Do(t, "GET", fmt.Sprintf("/api/items/%d", id), nil, c))
	if len(d.Releases) != 1 || d.Releases[0].Platform != "Windows" || len(d.Releases[0].History) != 1 {
		t.Fatalf("releases %+v", d.Releases)
	}
	if got := changes(t, a, c); len(got) != 1 || got[0].Changes[0].Platform != "Windows" {
		t.Fatalf("changes %+v", got)
	}
	if e := decode[[]httpapi.CalendarEntry](t, a.Do(t, "GET", "/api/calendar/month?month=2026-06", nil, c)); len(e) != 1 || e[0].Platform != "Windows" {
		t.Fatalf("calendar %+v", e)
	}
	assertEvents(t, ics(t, a, feed), `fake:77:6:europe@hyper 20260621 Keyed (Windows\, europe)`)
}
