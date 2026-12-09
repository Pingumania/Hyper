package tmdb

import (
	"testing"

	"hyper/internal/provider"
)

func TestSeriesStatusCoversEveryTMDBValue(t *testing.T) {
	for status, want := range map[string]string{
		"Returning Series": provider.Returning, "In Production": provider.Returning, "Planned": provider.Returning, "Pilot": provider.Returning,
		"Ended": provider.Ended, "Canceled": provider.Ended, "": "",
	} {
		if got := (series{Status: status}).item().SeriesStatus; got != want {
			t.Errorf("%q: got %q, want %q", status, got, want)
		}
	}
}
