package tmdb_test

import (
	"context"
	"testing"
)

// Each recorded series gets the Air time of its first known network, else of its first origin country; the episode dates
// are the recorded TMDB days the table entries were checked against.
func TestAirTimeFromNetworkElseOriginCountryRecorded(t *testing.T) {
	for _, tc := range []struct {
		id, zone, clock string
		ep              episodeKey
		date            string
	}{
		{"tv/66732", "America/New_York", "03:00", episodeKey{4, 1}, "2022-05-27"}, // Netflix
		{"tv/76479", "UTC", "00:00", episodeKey{4, 1}, "2024-06-13"},              // Prime Video
		{"tv/1416", "America/New_York", "21:00", episodeKey{22, 1}, "2025-10-09"}, // ABC, by origin country US
		{"tv/1429", "Asia/Tokyo", "23:00", episodeKey{1, 1}, "2013-04-07"},        // MBS, by origin country JP
	} {
		item, err := replay(t, "testdata").Fetch(context.Background(), tc.id, "en")
		if err != nil {
			t.Fatal(err)
		}
		if item.AirZone != tc.zone || item.AirClock != tc.clock {
			t.Errorf("%s: Air time %q %q", tc.id, item.AirZone, item.AirClock)
		}
		if got := episodes(t, item)[tc.ep].Date; got != tc.date {
			t.Errorf("%s S%dE%d: %q", tc.id, tc.ep.season, tc.ep.episode, got)
		}
	}
}

func TestAirTimeUnknownNetworkAndCountry(t *testing.T) {
	item, err := replay(t, "testdata/handmade").Fetch(context.Background(), "tv/1", "en")
	if err != nil {
		t.Fatal(err)
	}
	if item.AirZone != "" || item.AirClock != "" {
		t.Fatalf("Air time %q %q", item.AirZone, item.AirClock)
	}
}
