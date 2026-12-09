package tmdb_test

import (
	"context"
	"slices"
	"testing"

	"hyper/internal/provider"
)

type episodeKey struct{ season, episode int }

func episodes(t *testing.T, item provider.Item) map[episodeKey]provider.Release {
	t.Helper()
	m := map[episodeKey]provider.Release{}
	for _, r := range item.Releases {
		k := episodeKey{r.Season, r.Episode}
		if _, dup := m[k]; dup || r.Country != "" || r.ReleaseType != "" || r.Platform != "" {
			t.Errorf("bad episode Release %+v", r)
		}
		m[k] = r
	}
	return m
}

func TestFetchSeriesGreysAnatomyRecorded(t *testing.T) {
	item, err := replay(t, "testdata").Fetch(context.Background(), "tv/1416", "en")
	if err != nil {
		t.Fatal(err)
	}
	if item.ProviderID != "tv/1416" || item.MediaType != provider.Series || item.Name != "Grey's Anatomy" || item.OriginalLang != "en" ||
		item.Tagline != "Begin again." || item.Cover != "https://image.tmdb.org/t/p/original/gO8Fo47KV1opiutRDdBS5jclTQB.jpg" {
		t.Fatalf("item: %+v", item)
	}
	if item.SeriesStatus != provider.Returning || item.Date != "2005-03-27" || item.Precision != provider.Day {
		t.Fatalf("status/date: %q %q %q", item.SeriesStatus, item.Date, item.Precision)
	}
	if !slices.Equal(item.Genres, []string{"Drama"}) {
		t.Fatalf("details: %+v", item.Details)
	}
	eps := episodes(t, item)
	// Every episode of every season, specials (season 0) included.
	if len(eps) != 538 {
		t.Fatalf("got %d episodes", len(eps))
	}
	for k, want := range map[episodeKey]string{{1, 1}: "2005-03-27", {23, 6}: "2026-11-19", {23, 7}: "2027-01-07", {0, 1}: "2006-02-14"} {
		if r := eps[k]; r.Date != want || r.Precision != provider.Day {
			t.Errorf("S%dE%d: %+v, want %s", k.season, k.episode, r, want)
		}
	}
}

func TestFetchSeriesBreakingBadRecorded(t *testing.T) {
	item, err := replay(t, "testdata").Fetch(context.Background(), "tv/1396", "en")
	if err != nil {
		t.Fatal(err)
	}
	if item.SeriesStatus != provider.Ended {
		t.Fatalf("status %q", item.SeriesStatus)
	}
	eps := episodes(t, item)
	if len(eps) != 9+7+13+13+13+16 {
		t.Fatalf("got %d episodes", len(eps))
	}
	// A special without an air date is a TBA Release.
	if r := eps[episodeKey{0, 6}]; r.Date != "" || r.Precision != provider.TBA {
		t.Fatalf("S0E6 %+v", r)
	}
	if r := eps[episodeKey{5, 16}]; r.Date != "2013-09-29" || r.Precision != provider.Day || r.Name != "Felina" {
		t.Fatalf("finale %+v", r)
	}
	if r := eps[episodeKey{1, 2}]; r.Name != "Cat's in the Bag..." {
		t.Fatalf("S1E2 %+v", r)
	}
}

func TestFetchSeriesSkipsFinishedSeasons(t *testing.T) {
	item, err := replay(t, "testdata").FetchSeries(context.Background(), "tv/1396", "en", []int{0, 1, 2, 3, 4})
	if err != nil {
		t.Fatal(err)
	}
	eps := episodes(t, item)
	if len(eps) != 16 {
		t.Fatalf("got %d episodes, want only season 5", len(eps))
	}
	for k := range eps {
		if k.season != 5 {
			t.Fatalf("skipped season fetched: %v", k)
		}
	}
	if item.Name != "Breaking Bad" || item.SeriesStatus != provider.Ended {
		t.Fatalf("summary not fetched: %+v", item)
	}
}
