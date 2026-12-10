package app_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"hyper/internal/apptest"
	"hyper/internal/httpapi"
	"hyper/internal/provider"
)

var (
	dune = provider.Item{
		ProviderID: "movie/1", MediaType: provider.Movie, Name: "Dune: Part Three", OriginalName: "Dune: Part Three", OriginalLang: "en",
		Releases: []provider.Release{
			{Country: "US", ReleaseType: provider.Theatrical, Date: "2026-06-12", Precision: provider.Day},
			{Country: "US", ReleaseType: provider.Digital, Date: "2026-07-01", Precision: provider.Month},
			{Country: "DE", ReleaseType: provider.Theatrical, Date: "2026-06-05", Precision: provider.Day},
		},
	}
	// abroad has no US Release, so only its earliest Release anywhere counts.
	abroad = provider.Item{
		ProviderID: "movie/2", MediaType: provider.Movie, Name: "Abroad", OriginalName: "Abroad", OriginalLang: "ja",
		Releases: []provider.Release{
			{Country: "FR", ReleaseType: provider.Theatrical, Date: "2026-06-25", Precision: provider.Day},
			{Country: "JP", ReleaseType: provider.Theatrical, Date: "2026-06-20", Precision: provider.Day},
		},
	}
	vague = provider.Item{
		ProviderID: "movie/3", MediaType: provider.Movie, Name: "Vague", OriginalName: "Vague", OriginalLang: "en",
		Releases: []provider.Release{
			{Country: "US", ReleaseType: provider.Theatrical, Date: "2026-10-01", Precision: provider.Quarter},
			{Country: "US", ReleaseType: provider.Physical, Precision: provider.TBA},
		},
	}
	// old was released before the test clock's today, 2026-06-01.
	old = provider.Item{
		ProviderID: "movie/4", MediaType: provider.Movie, Name: "Old", OriginalName: "Old", OriginalLang: "en",
		Releases: []provider.Release{
			{Country: "US", ReleaseType: provider.Theatrical, Date: "2026-05-29", Precision: provider.Day},
			{Country: "US", ReleaseType: provider.Digital, Date: "2026-01-01", Precision: provider.Year},
		},
	}
)

// trackAll adds items to the fake Provider and tracks each through search and the Library API.
func trackAll(t *testing.T, a *apptest.App, c *http.Cookie, items ...provider.Item) map[string]int64 {
	t.Helper()
	a.Provider.Add(items...)
	ids := map[string]int64{}
	for _, it := range items {
		id := search(t, a, c, url.QueryEscape(it.Name))[0].ID
		if res := a.Do(t, "PUT", fmt.Sprintf("/api/library/%d", id), struct{}{}, c); res.Code != http.StatusNoContent {
			t.Fatalf("track %s: status %d", it.Name, res.Code)
		}
		ids[it.Name] = id
	}
	return ids
}

func entry(name, country, releaseType, date, precision string) string {
	return fmt.Sprintf("%s %s %s %s %s", name, country, releaseType, date, precision)
}

func entries(es []httpapi.CalendarEntry) []string {
	out := []string{}
	for _, e := range es {
		out = append(out, entry(e.Name, e.Country, e.ReleaseType, e.Date, e.Precision))
	}
	return out
}

func assertEntries(t *testing.T, got []httpapi.CalendarEntry, want ...string) {
	t.Helper()
	g := entries(got)
	if fmt.Sprint(g) != fmt.Sprint(want) {
		t.Fatalf("entries:\n got %q\nwant %q", g, want)
	}
}

func TestMonthShowsRegionReleasesElseEarliestAnywhere(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	ids := trackAll(t, a, c, dune, abroad, vague, old)

	got := decode[[]httpapi.CalendarEntry](t, a.Do(t, "GET", "/api/calendar/month?month=2026-06", nil, c))
	assertEntries(t, got,
		entry("Dune: Part Three", "US", "theatrical", "2026-06-12", "day"),
		entry("Abroad", "JP", "theatrical", "2026-06-20", "day"),
	)
	if got[0].ItemID != ids["Dune: Part Three"] || got[0].MediaType != "movie" {
		t.Fatalf("entry %+v", got[0])
	}

	// The month-precision Release is a banner across July.
	july := decode[[]httpapi.CalendarEntry](t, a.Do(t, "GET", "/api/calendar/month?month=2026-07", nil, c))
	assertEntries(t, july, entry("Dune: Part Three", "US", "digital", "2026-07-01", "month"))
}

func TestCalendarBadParams(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	for _, path := range []string{
		"/api/calendar/month", "/api/calendar/month?month=2026-13", "/api/calendar/year?year=26",
		"/api/calendar/agenda?type=book",
	} {
		if res := a.Do(t, "GET", path, nil, c); res.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d", path, res.Code)
		}
	}
}

func TestAgendaEndsWithLater(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	trackAll(t, a, c, dune, abroad, vague, old)

	got := decode[httpapi.Agenda](t, a.Do(t, "GET", "/api/calendar/agenda", nil, c))
	assertEntries(t, got.Entries,
		entry("Dune: Part Three", "US", "theatrical", "2026-06-12", "day"),
		entry("Abroad", "JP", "theatrical", "2026-06-20", "day"),
		entry("Dune: Part Three", "US", "digital", "2026-07-01", "month"),
	)
	// Old's 2026 is not over yet; its past day Release is gone.
	assertEntries(t, got.Later,
		entry("Old", "US", "digital", "2026-01-01", "year"),
		entry("Vague", "US", "theatrical", "2026-10-01", "quarter"),
		entry("Vague", "US", "physical", "", "tba"),
	)

	a.Clock.Set(apptest.Start.AddDate(0, 7, 0))
	c = a.Login(t, "admin", "admin-password")
	got = decode[httpapi.Agenda](t, a.Do(t, "GET", "/api/calendar/agenda", nil, c))
	assertEntries(t, got.Entries)
	assertEntries(t, got.Later, entry("Vague", "US", "physical", "", "tba"))
}

func TestYearShowsDatedReleases(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	trackAll(t, a, c, dune, vague)

	got := decode[[]httpapi.CalendarEntry](t, a.Do(t, "GET", "/api/calendar/year?year=2026", nil, c))
	assertEntries(t, got,
		entry("Dune: Part Three", "US", "theatrical", "2026-06-12", "day"),
		entry("Dune: Part Three", "US", "digital", "2026-07-01", "month"),
		entry("Vague", "US", "theatrical", "2026-10-01", "quarter"),
	)
	assertEntries(t, decode[[]httpapi.CalendarEntry](t, a.Do(t, "GET", "/api/calendar/year?year=2027", nil, c)))
}

func TestCalendarMediaTypeFilter(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	trackAll(t, a, c, dune)

	assertEntries(t, decode[[]httpapi.CalendarEntry](t, a.Do(t, "GET", "/api/calendar/month?month=2026-06&type=game", nil, c)))
	assertEntries(t, decode[[]httpapi.CalendarEntry](t, a.Do(t, "GET", "/api/calendar/month?month=2026-06&type=movie", nil, c)),
		entry("Dune: Part Three", "US", "theatrical", "2026-06-12", "day"))
	assertEntries(t, decode[httpapi.Agenda](t, a.Do(t, "GET", "/api/calendar/agenda?type=series", nil, c)).Entries)
}

func TestCalendarShowsMovieWithoutReleasesByItsShallowDate(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	trackAll(t, a, c, undated)

	assertEntries(t, decode[httpapi.Agenda](t, a.Do(t, "GET", "/api/calendar/agenda", nil, c)).Later,
		entry("The Matrix 5", "", "", "", "tba"))
}

func TestCalendarShowsOnlyOwnLibrary(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	trackAll(t, a, c, dune)
	a.CreateLocalUser(t, "bob", "bob-password", "user")
	bob := a.Login(t, "bob", "bob-password")

	assertEntries(t, decode[[]httpapi.CalendarEntry](t, a.Do(t, "GET", "/api/calendar/month?month=2026-06", nil, bob)))
}

func gameEntries(es []httpapi.CalendarEntry) []string {
	out := []string{}
	for _, e := range es {
		out = append(out, fmt.Sprintf("%s %s %s %s", e.Platform, e.Region, e.Date, e.Precision))
	}
	return out
}

func TestCalendarShowsOneGameReleasePerPlatformForRegion(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	trackAll(t, a, c, hollow)
	for region, want := range map[string][]string{
		// Mapped region first.
		"DE": {"Nintendo Switch japan 2025-09-01 day", "PC europe 2025-11-14 day"},
		"US": {"PC north_america 2025-11-07 day", "Nintendo Switch north_america 2025-12-01 month"},
		// Unmapped country: worldwide, else earliest.
		"ZA": {"Nintendo Switch japan 2025-09-01 day", "PC worldwide 2025-11-10 day"},
	} {
		if res := a.Do(t, "PATCH", "/api/me", map[string]string{"region": region}, c); res.Code != http.StatusOK {
			t.Fatalf("region %s: status %d", region, res.Code)
		}
		got := gameEntries(decode[[]httpapi.CalendarEntry](t, a.Do(t, "GET", "/api/calendar/year?year=2025", nil, c)))
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s: entries %q, want %q", region, got, want)
		}
		later := gameEntries(decode[httpapi.Agenda](t, a.Do(t, "GET", "/api/calendar/agenda", nil, c)).Later)
		if fmt.Sprint(later) != "[PlayStation 5 worldwide  tba]" {
			t.Errorf("%s: later %q", region, later)
		}
	}
}

func TestCalendarEntriesCarryTheItemCover(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	o := newOrigin(t, 8)
	trackAll(t, a, c, withCover(dune, o.URL+"/dune.png"), abroad)

	got := decode[httpapi.Agenda](t, a.Do(t, "GET", "/api/calendar/agenda", nil, c)).Entries
	summary := search(t, a, c, "Dune")[0]
	if got[0].Name != "Dune: Part Three" || got[0].Cover != summary.Cover || !strings.HasPrefix(got[0].Cover, "/images/") {
		t.Fatalf("dune cover %q, summary %q", got[0].Cover, summary.Cover)
	}
	if got[1].Name != "Abroad" || got[1].Cover != "" {
		t.Fatalf("abroad cover %q", got[1].Cover)
	}

	get(t, a, c, summary.Cover)
	got = decode[httpapi.Agenda](t, a.Do(t, "GET", "/api/calendar/agenda", nil, c)).Entries
	if got[0].CoverBlurhash == "" || got[2].CoverBlurhash != got[0].CoverBlurhash {
		t.Fatalf("blurhash %q %q", got[0].CoverBlurhash, got[2].CoverBlurhash)
	}
}
