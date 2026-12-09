package app_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"hyper/internal/apptest"
	"hyper/internal/httpapi"
	"hyper/internal/provider"
)

func setTimeZone(t *testing.T, a *apptest.App, c *http.Cookie, tz string) {
	t.Helper()
	res := a.Do(t, "PATCH", "/api/me", map[string]string{"timeZone": tz}, c)
	if me := decode[httpapi.Me](t, res); me.TimeZone != tz {
		t.Fatalf("time zone %q, want %q", me.TimeZone, tz)
	}
}

func TestTimeZoneIsSetThroughAPI(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	if me := decode[httpapi.Me](t, a.Do(t, "GET", "/api/me", nil, c)); me.TimeZone != "" {
		t.Fatalf("unset time zone %q", me.TimeZone)
	}
	setTimeZone(t, a, c, "Europe/Berlin")
	if me := decode[httpapi.Me](t, a.Do(t, "GET", "/api/me", nil, c)); me.TimeZone != "Europe/Berlin" {
		t.Fatalf("time zone %q", me.TimeZone)
	}
	for _, bad := range []string{"", "Local", "UTC+2", "Mars/Olympus"} {
		if res := a.Do(t, "PATCH", "/api/me", map[string]string{"timeZone": bad}, c); res.Code != http.StatusBadRequest {
			t.Errorf("%q: status %d", bad, res.Code)
		}
	}
}

// Air times as the TMDB adapter sets them from its Air time table; unknownNetwork has none.
var (
	primeTime = provider.Item{
		ProviderID: "tv/10", MediaType: provider.Series, Name: "Prime Time", OriginalName: "Prime Time", OriginalLang: "en",
		AirZone: "America/New_York", AirClock: "21:00",
		Releases: []provider.Release{{Season: 1, Episode: 1, Date: "2026-06-04", Precision: provider.Day}},
	}
	streamingDrop = provider.Item{
		ProviderID: "tv/11", MediaType: provider.Series, Name: "Streaming Drop", OriginalName: "Streaming Drop", OriginalLang: "en",
		AirZone: "UTC", AirClock: "00:00",
		Releases: []provider.Release{{Season: 1, Episode: 1, Date: "2026-06-10", Precision: provider.Day}},
	}
	unknownNetwork = provider.Item{
		ProviderID: "tv/12", MediaType: provider.Series, Name: "Unknown Network", OriginalName: "Unknown Network", OriginalLang: "en",
		Releases: []provider.Release{{Season: 1, Episode: 1, Date: "2026-06-20", Precision: provider.Day}},
	}
)

func episode(name, date string) string { return entry(name, "", "", date, "day") }

func TestEpisodesFallOnTheirLocalDay(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	trackAll(t, a, c, primeTime, streamingDrop, unknownNetwork)
	month := func() []httpapi.CalendarEntry {
		return decode[[]httpapi.CalendarEntry](t, a.Do(t, "GET", "/api/calendar/month?month=2026-06", nil, c))
	}

	setTimeZone(t, a, c, "Europe/Berlin")
	assertEntries(t, month(),
		episode("Prime Time", "2026-06-05"),
		episode("Streaming Drop", "2026-06-10"),
		episode("Unknown Network", "2026-06-20"),
	)
	assertEvents(t, ics(t, a, newFeed(t, a, c)),
		"fake:tv/10:1:1@hyper 20260605 Prime Time S01E01",
		"fake:tv/11:1:1@hyper 20260610 Streaming Drop S01E01",
		"fake:tv/12:1:1@hyper 20260620 Unknown Network S01E01",
	)

	setTimeZone(t, a, c, "America/Los_Angeles")
	assertEntries(t, month(),
		episode("Prime Time", "2026-06-04"),
		episode("Streaming Drop", "2026-06-09"),
		episode("Unknown Network", "2026-06-20"),
	)
}

func TestChangesAreGroupedByTheUsersDay(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	id := trackOne(t, a, c, duneThree)
	a.Clock.Set(time.Date(2026, 6, 1, 23, 30, 0, 0, time.UTC))
	a.Provider.Add(delayDune())
	if res := a.Do(t, "POST", fmt.Sprintf("/api/items/%d/refresh", id), struct{}{}, c); res.Code != http.StatusNoContent {
		t.Fatalf("refresh: status %d", res.Code)
	}
	day := func() string {
		gs := decode[[]httpapi.ChangeGroup](t, a.Do(t, "GET", "/api/changes", nil, c))
		if len(gs) != 1 {
			t.Fatalf("groups %+v", gs)
		}
		return gs[0].Day
	}
	if got := day(); got != "2026-06-01" {
		t.Fatalf("instance UTC day %s", got)
	}
	// Without a user Time zone the instance time zone applies: the zone of the app's clock.
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
	a.Clock.Set(a.Clock.Now().In(tokyo))
	if got := day(); got != "2026-06-02" {
		t.Fatalf("instance Tokyo day %s", got)
	}
	setTimeZone(t, a, c, "America/New_York")
	if got := day(); got != "2026-06-01" {
		t.Fatalf("New York day %s", got)
	}
	setTimeZone(t, a, c, "Asia/Tokyo")
	if got := day(); got != "2026-06-02" {
		t.Fatalf("Tokyo day %s", got)
	}
}

func TestTodayIsTheUsersDay(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	ids := trackAll(t, a, c, dated("movie/1", "Out June First", provider.Movie, "2026-06-01", provider.Day), primeTime)
	a.Clock.Set(time.Date(2026, 6, 1, 20, 0, 0, 0, time.UTC))
	agenda := func() []httpapi.CalendarEntry {
		return decode[httpapi.Agenda](t, a.Do(t, "GET", "/api/calendar/agenda", nil, c)).Entries
	}
	released := func() string { return names(items(t, a, c, "/api/library?list=released")) }

	setTimeZone(t, a, c, "America/New_York")
	assertEntries(t, agenda(), entry("Out June First", "", "", "2026-06-01", "day"), episode("Prime Time", "2026-06-04"))
	setTimeZone(t, a, c, "Asia/Tokyo") // already 2026-06-02
	assertEntries(t, agenda(), episode("Prime Time", "2026-06-05"))

	a.Clock.Set(time.Date(2026, 5, 31, 20, 0, 0, 0, time.UTC))
	if got := released(); got != "[Out June First]" {
		t.Fatalf("released in Tokyo %s", got)
	}
	setTimeZone(t, a, c, "America/New_York") // still 2026-05-31
	if got := released(); got != "[]" {
		t.Fatalf("released in New York %s", got)
	}

	// Prime Time airs 2026-06-04 21:00 New York, which is 2026-06-05 in Berlin.
	a.Clock.Set(time.Date(2026, 6, 5, 6, 0, 0, 0, time.UTC))
	detail := func() httpapi.ItemDetail {
		return decode[httpapi.ItemDetail](t, a.Do(t, "GET", fmt.Sprintf("/api/items/%d", ids["Prime Time"]), nil, c))
	}
	setTimeZone(t, a, c, "Europe/Berlin")
	if d := detail(); d.NextEpisode == nil || d.NextEpisode.Date != "2026-06-04" || d.NextEpisode.LocalDay != "2026-06-05" {
		t.Fatalf("next episode in Berlin %+v", d.NextEpisode)
	}
	setTimeZone(t, a, c, "America/New_York")
	if d := detail(); d.NextEpisode != nil {
		t.Fatalf("next episode in New York %+v", d.NextEpisode)
	}
}
