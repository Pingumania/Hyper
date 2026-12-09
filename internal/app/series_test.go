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

// greys is a returning series at apptest.Start (2026-06-01): season 1 and the special aired, season 2 is airing.
var greys = provider.Item{
	ProviderID: "tv/1", MediaType: provider.Series, Name: "Greys", OriginalName: "Greys", OriginalLang: "en",
	Date: "2026-01-10", Precision: provider.Day, SeriesStatus: provider.Returning,
	Releases: []provider.Release{
		{Season: 1, Episode: 1, Date: "2026-01-10", Precision: provider.Day},
		{Season: 1, Episode: 2, Date: "2026-01-17", Precision: provider.Day},
		{Season: 0, Episode: 1, Date: "2026-02-01", Precision: provider.Day},
		{Season: 2, Episode: 1, Date: "2026-05-28", Precision: provider.Day},
		{Season: 2, Episode: 2, Date: "2026-06-04", Precision: provider.Day},
		{Season: 2, Episode: 3, Date: "2026-06-11", Precision: provider.Day},
		{Season: 2, Episode: 4, Precision: provider.TBA},
	},
}

// bad is an ended series whose last episode aired long ago.
var bad = provider.Item{
	ProviderID: "tv/2", MediaType: provider.Series, Name: "Bad", OriginalName: "Bad", OriginalLang: "en",
	Date: "2008-01-20", Precision: provider.Day, SeriesStatus: provider.Ended,
	Releases: []provider.Release{
		{Season: 1, Episode: 1, Date: "2008-01-20", Precision: provider.Day},
		{Season: 2, Episode: 1, Date: "2009-03-08", Precision: provider.Day},
	},
}

func ep(season, episode int, date, precision string) httpapi.Release {
	// Without an Air time the Local day is the provider's day.
	return httpapi.Release{Season: &season, Episode: &episode, Date: date, Precision: precision, LocalDay: date, History: []httpapi.DateChange{}}
}

func TestSeriesDetailShowsStatusNextEpisodeAndEpisodes(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	a.Provider.Add(greys)
	s := search(t, a, c, "greys")
	if len(s) != 1 || s[0].MediaType != "series" {
		t.Fatalf("search %+v", s)
	}
	d := decode[httpapi.ItemDetail](t, a.Do(t, "GET", fmt.Sprintf("/api/items/%d", s[0].ID), nil, c))
	if d.SeriesStatus != "returning" {
		t.Fatalf("status %q", d.SeriesStatus)
	}
	if want := ep(2, 2, "2026-06-04", "day"); !reflect.DeepEqual(d.NextEpisode, &want) {
		t.Fatalf("next episode %+v", d.NextEpisode)
	}
	want := []httpapi.Release{
		ep(0, 1, "2026-02-01", "day"),
		ep(1, 1, "2026-01-10", "day"), ep(1, 2, "2026-01-17", "day"),
		ep(2, 1, "2026-05-28", "day"), ep(2, 2, "2026-06-04", "day"), ep(2, 3, "2026-06-11", "day"), ep(2, 4, "", "tba"),
	}
	if !reflect.DeepEqual(d.Releases, want) {
		t.Fatalf("releases %+v", d.Releases)
	}

	a.Provider.Add(bad)
	id := search(t, a, c, "bad")[0].ID
	d = decode[httpapi.ItemDetail](t, a.Do(t, "GET", fmt.Sprintf("/api/items/%d", id), nil, c))
	if d.SeriesStatus != "ended" || d.NextEpisode != nil {
		t.Fatalf("ended series: %q %+v", d.SeriesStatus, d.NextEpisode)
	}
}

func TestSeriesDetailShowsEpisodeNamesAndSyncRenamesThem(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	named := bad
	named.Releases = slices.Clone(bad.Releases)
	named.Releases[0].Name = "Pilot"
	named.Releases[1].Name = "Episode 1"
	id := trackOne(t, a, c, named)
	names := func() []string {
		var out []string
		for _, r := range decode[httpapi.ItemDetail](t, a.Do(t, "GET", fmt.Sprintf("/api/items/%d", id), nil, c)).Releases {
			out = append(out, r.Name)
		}
		return out
	}
	if got := names(); !slices.Equal(got, []string{"Pilot", "Episode 1"}) {
		t.Fatalf("names %q", got)
	}

	named.Releases = slices.Clone(named.Releases)
	named.Releases[1].Name = "Seven Thirty-Seven"
	a.Provider.Add(named)
	syncDue(t, a)
	if got := names(); !slices.Equal(got, []string{"Pilot", "Seven Thirty-Seven"}) {
		t.Fatalf("names after sync %q", got)
	}
	if got := changes(t, a, c); len(got) != 0 {
		t.Fatalf("a rename is no Date change: %+v", got)
	}
}

func TestSeriesIsNeverReleased(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	trackAll(t, a, c, bad)
	if got := decode[httpapi.Page[httpapi.ItemSummary]](t, a.Do(t, "GET", "/api/library?list=released", nil, c)).Items; len(got) != 0 {
		t.Fatalf("released %+v", got)
	}
}

func TestSyncRecordsEpisodeDateChanges(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	id := trackOne(t, a, c, greys)
	moved := greys
	moved.Releases = slices.Clone(greys.Releases)
	moved.Releases[5].Date = "2026-06-18" // S2E3
	moved.Releases = moved.Releases[:6]   // S2E4 dropped
	a.Provider.Add(moved)
	a.Clock.Advance(24 * time.Hour)
	runWorker(t, a)

	got := changes(t, a, c)
	s2, e3, e4 := 2, 3, 4
	at := a.Clock.Now().Unix()
	want := []httpapi.Change{
		{Season: &s2, Episode: &e4, DateChange: httpapi.DateChange{OldPrecision: "tba", ChangedAt: at}},
		{Season: &s2, Episode: &e3, DateChange: httpapi.DateChange{OldDate: "2026-06-11", OldPrecision: "day", NewDate: "2026-06-18", NewPrecision: "day", ChangedAt: at}},
	}
	if len(got) != 1 || got[0].ItemID != id || !reflect.DeepEqual(got[0].Changes, want) {
		t.Fatalf("changes %+v", got)
	}
	d := decode[httpapi.ItemDetail](t, a.Do(t, "GET", fmt.Sprintf("/api/items/%d", id), nil, c))
	for _, r := range d.Releases {
		if n := len(r.History); (*r.Season == 2 && *r.Episode == 3) != (n == 1) {
			t.Errorf("S%dE%d history %+v", *r.Season, *r.Episode, r.History)
		}
	}
}

func TestSeriesSyncTiers(t *testing.T) {
	// greysLater has no episode within 90 days, so only its returning status makes it daily.
	greysLater := greys
	greysLater.Releases = greys.Releases[:3]
	for _, tc := range []struct {
		name     string
		it       provider.Item
		interval time.Duration
	}{
		{"returning series is daily", greysLater, 24 * time.Hour},
		{"ended series is monthly", bad, 30 * 24 * time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := apptest.New(t)
			c := a.LoginAdmin(t)
			trackOne(t, a, c, tc.it)
			runWorker(t, a)
			a.Clock.Advance(tc.interval - time.Hour)
			runWorker(t, a)
			if n := a.Provider.Fetches(tc.it.ProviderID); n != 1 {
				t.Fatalf("synced before due: fetches = %d", n)
			}
			a.Clock.Set(apptest.Start.Add(tc.interval))
			runWorker(t, a)
			if n := a.Provider.Fetches(tc.it.ProviderID); n != 2 {
				t.Fatalf("not synced when due: fetches = %d", n)
			}
		})
	}
}

func TestSeriesSyncSkipsFinishedSeasonsUntilMonthly(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	german(t, a)
	trackOne(t, a, c, greys)
	for day := 1; day <= 29; day++ {
		a.Clock.Set(apptest.Start.Add(time.Duration(day) * 24 * time.Hour))
		runWorker(t, a)
		// Specials and season 1 aired in full; season 2 is the last season, so it can still grow.
		if got := a.Provider.Skipped(greys.ProviderID); !slices.Equal(got, []int{0, 1}) {
			t.Fatalf("day %d: skipped %v", day, got)
		}
	}
	a.Clock.Set(apptest.Start.Add(30 * 24 * time.Hour))
	runWorker(t, a)
	if got := a.Provider.Skipped(greys.ProviderID); len(got) != 0 {
		t.Fatalf("monthly: skipped %v", got)
	}
	if n := a.Provider.Fetches(greys.ProviderID); n != 62 {
		t.Fatalf("fetches = %d, want 31 syncs in 2 Languages", n)
	}
}

func TestEpisodesInCalendarAndFeed(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	trackAll(t, a, c, greys)

	got := decode[[]httpapi.CalendarEntry](t, a.Do(t, "GET", "/api/calendar/month?month=2026-06&type=series", nil, c))
	if len(got) != 2 || *got[0].Season != 2 || *got[0].Episode != 2 || got[0].Date != "2026-06-04" || *got[1].Episode != 3 {
		t.Fatalf("month %+v", got)
	}
	assertEvents(t, ics(t, a, newFeed(t, a, c)+"?type=series"),
		`fake:tv/1:1:1@hyper 20260110 Greys S01E01`,
		`fake:tv/1:1:2@hyper 20260117 Greys S01E02`,
		`fake:tv/1:0:1@hyper 20260201 Greys S00E01`,
		`fake:tv/1:2:1@hyper 20260528 Greys S02E01`,
		`fake:tv/1:2:2@hyper 20260604 Greys S02E02`,
		`fake:tv/1:2:3@hyper 20260611 Greys S02E03`,
	)
	if res := a.Do(t, "GET", "/api/calendar/agenda?type=series", nil, c); res.Code != http.StatusOK {
		t.Fatalf("agenda: status %d", res.Code)
	}
}
