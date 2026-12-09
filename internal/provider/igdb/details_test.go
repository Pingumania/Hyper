package igdb_test

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"hyper/internal/provider"
)

func TestFetchGameDetailsRecorded(t *testing.T) {
	// Recorded games hold bare IDs for expandable fields; only scalar fields become details.
	it, err := replay(t, "testdata", nil).Fetch(context.Background(), "1942", "en")
	if err != nil {
		t.Fatal(err)
	}
	wantRatings := []provider.Rating{{Source: "IGDB", Score: 93.7691817219178, Count: 5571}, {Source: "Critics", Score: 91.73076923076923, Count: 26}}
	if !reflect.DeepEqual(it.Details.Ratings, wantRatings) {
		t.Errorf("ratings %+v", it.Details.Ratings)
	}
	if !reflect.DeepEqual(it.Details.Links, []provider.Link{{Name: "IGDB", URL: "https://www.igdb.com/games/the-witcher-3-wild-hunt"}}) {
		t.Errorf("links %+v", it.Details.Links)
	}
	if it.Cover != "" || it.Genres != nil || it.Related != nil || it.Details.TimeToBeat != nil {
		t.Errorf("unexpanded fields filled: %q %v %+v", it.Cover, it.Genres, it.Related)
	}
}

func TestFetchGameDetailsHandmade(t *testing.T) {
	it, err := replay(t, "testdata/handmade", nil).Fetch(context.Background(), "1942", "en")
	if err != nil {
		t.Fatal(err)
	}
	if it.Cover != "https://images.igdb.com/igdb/image/upload/t_cover_big/co2e1n.jpg" {
		t.Errorf("cover %q", it.Cover)
	}
	if !slices.Equal(it.Genres, []string{"Role-playing (RPG)", "Adventure"}) || !slices.Equal(it.Keywords, []string{"monsters", "magic"}) {
		t.Errorf("genres %v keywords %v", it.Genres, it.Keywords)
	}
	if len(it.Releases) != 6 {
		t.Errorf("releases %d", len(it.Releases))
	}
	d := it.Details
	want := provider.Details{
		TimeToBeat:   &provider.TimeToBeat{Hastily: 186840, Normally: 371520, Completely: 615600},
		Themes:       []string{"Action", "Fantasy", "Open world"},
		AgeRatings:   []provider.AgeRating{{System: "ESRB", Rating: "M"}, {System: "PEGI", Rating: "18"}},
		GameModes:    []string{"Single player"},
		Perspectives: []string{"Third person"},
		Multiplayer:  []provider.Multiplayer{{Platform: "PC (Microsoft Windows)", OnlineMax: 2, OfflineMax: 1, OnlineCoopMax: 2, OnlineCoop: true}},
		Languages:    []string{"English", "German"},
		Engines:      []string{"REDengine 3"},
		Developers:   []string{"CD Projekt RED"},
		Publishers:   []string{"CD Projekt", "Bandai Namco Entertainment"},
		Videos:       []provider.Video{{Name: "Trailer", URL: "https://www.youtube.com/watch?v=c0i88t0Kacs", Thumbnail: "https://i.ytimg.com/vi/c0i88t0Kacs/hqdefault.jpg"}},
		Screenshots:  []string{"https://images.igdb.com/igdb/image/upload/t_screenshot_big/em1y2ugcwy2myuhvb9db.jpg"},
		Artwork:      []string{"https://images.igdb.com/igdb/image/upload/t_1080p/ar5l8.jpg"},
		Ratings:      d.Ratings,
		Links: []provider.Link{
			{Name: "IGDB", URL: "https://www.igdb.com/games/the-witcher-3-wild-hunt"},
			{Name: "Official Website", URL: "https://thewitcher.com/en/witcher3"},
			{Name: "Steam", URL: "https://store.steampowered.com/app/292030"},
		},
	}
	if !reflect.DeepEqual(d, want) {
		t.Errorf("details\n got %+v\nwant %+v", d, want)
	}
	type rel struct{ relation, id, name, date, precision string }
	var got []rel
	for _, r := range it.Related {
		got = append(got, rel{r.Relation, r.Item.ProviderID, r.Item.Name, r.Item.Date, r.Item.Precision})
	}
	wantRel := []rel{
		{provider.DLC, "157580", "Hearts of Stone", "2015-10-13", provider.Day},
		{provider.Expansion, "12503", "Blood and Wine", "2016-05-31", provider.Day},
		{provider.Remaster, "403150", "The Witcher 3: Wild Hunt - Complete Edition", "", provider.TBA},
		{provider.Franchise, "478", "The Witcher 2: Assassins of Kings", "", provider.TBA},
		{provider.Similar, "119133", "Elden Ring", "2022-02-25", provider.Day},
	}
	if !reflect.DeepEqual(got, wantRel) {
		t.Errorf("related\n got %+v\nwant %+v", got, wantRel)
	}
	if dlc := it.Related[0].Item; dlc.MediaType != provider.Game || dlc.Cover != "https://images.igdb.com/igdb/image/upload/t_cover_big/co1hos.jpg" || dlc.Popularity != 103 {
		t.Errorf("dlc %+v", dlc)
	}
}
