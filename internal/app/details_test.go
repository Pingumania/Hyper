package app_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"hyper/internal/apptest"
	"hyper/internal/provider"
)

var reloaded = provider.Item{
	ProviderID: "movie/604", MediaType: provider.Movie, Name: "The Matrix Reloaded", OriginalName: "The Matrix Reloaded", OriginalLang: "en",
	Date: "2003-05-15", Precision: provider.Day,
}

var animatrix = provider.Item{
	ProviderID: "movie/55931", MediaType: provider.Movie, Name: "The Animatrix", OriginalName: "The Animatrix", OriginalLang: "en",
	Precision: provider.TBA,
}

var matrixDetails = provider.Details{
	Runtime:    136,
	AgeRatings: []provider.AgeRating{{System: "US", Rating: "R"}},
	Languages:  []string{"English"},
	Cast:       []provider.Credit{{Name: "Keanu Reeves", Role: "Neo"}},
	Crew:       []provider.Credit{{Name: "Lana Wachowski", Role: "Director"}},
	Studios:    []string{"Warner Bros. Pictures"},
	Videos:     []provider.Video{{Name: "Trailer", Type: "Trailer", URL: "https://www.youtube.com/watch?v=vKQi3bBA1y8"}},
	Artwork:    []string{"https://img.example/matrix-backdrop.jpg"},
	Ratings:    []provider.Rating{{Source: "TMDB", Score: 82.66, Count: 29458}},
	Links:      []provider.Link{{Name: "IMDb", URL: "https://www.imdb.com/title/tt0133093"}},
}

func TestDetailReturnsDetailsSourceAndRelatedItems(t *testing.T) {
	a := apptest.New(t)
	m := matrix
	m.Details = matrixDetails
	m.Keywords = []string{"dystopia"}
	m.Related = []provider.Related{{Relation: provider.Sequel, Item: reloaded}, {Relation: provider.Similar, Item: animatrix}}
	a.Provider.Add(m, reloaded)
	c := a.LoginAdmin(t)
	id := search(t, a, c, "the+matrix")[0].ID

	d := detail(t, a, c, id)
	// Cast, videos and artwork are reshaped for the image route; the images tests cover them.
	want := matrixDetails
	want.Cast, want.Videos, want.Artwork = nil, nil, nil
	if d.Details == nil || !reflect.DeepEqual(d.Details.Details, want) || len(d.Details.Cast) != 1 || len(d.Details.Videos) != 1 || len(d.Details.Artwork) != 1 {
		t.Fatalf("details %+v", d.Details)
	}
	if d.Source != "fake" || d.RefreshedAt != apptest.Start.Unix() {
		t.Fatalf("source %q refreshed %d", d.Source, d.RefreshedAt)
	}
	if string(d.Keywords) != `["dystopia"]` {
		t.Fatalf("keywords %s", d.Keywords)
	}
	if len(d.Related) != 2 || d.Related[0].Relation != "sequel" || d.Related[0].Name != "The Matrix Reloaded" || d.Related[0].PrimaryReleaseDate != "2003-05-15" ||
		d.Related[1].Relation != "similar" || d.Related[1].Name != "The Animatrix" || d.Related[1].PrimaryReleasePrecision != "tba" {
		t.Fatalf("related %+v", d.Related)
	}
	if n := a.Provider.Fetches("movie/604"); n != 0 {
		t.Fatalf("related Item fetched %d times before it was opened", n)
	}
	if got := detail(t, a, c, d.Related[0].ID); got.Name != "The Matrix Reloaded" || len(got.Releases) != 0 {
		t.Fatalf("related detail %+v", got)
	}
}

func TestDetailOmitsEmptyFields(t *testing.T) {
	a := apptest.New(t)
	a.Provider.Add(undated)
	c := a.LoginAdmin(t)
	id := search(t, a, c, "matrix+5")[0].ID

	var got map[string]json.RawMessage
	if err := json.Unmarshal(a.Do(t, "GET", fmt.Sprintf("/api/items/%d", id), nil, c).Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"summary", "tagline", "genres", "keywords", "details", "related"} {
		if v, ok := got[k]; ok {
			t.Errorf("%s present: %s", k, v)
		}
	}
	if string(got["source"]) != `"fake"` {
		t.Errorf("source %s", got["source"])
	}
}

func TestRefetchReplacesRelatedItems(t *testing.T) {
	a := apptest.New(t)
	m := matrix
	m.Related = []provider.Related{{Relation: provider.Sequel, Item: reloaded}}
	a.Provider.Add(m)
	c := a.LoginAdmin(t)
	id := search(t, a, c, "the+matrix")[0].ID
	detail(t, a, c, id)

	m.Related = []provider.Related{{Relation: provider.Similar, Item: animatrix}}
	a.Provider.Add(m)
	if res := a.Do(t, "POST", fmt.Sprintf("/api/items/%d/refresh", id), struct{}{}, c); res.Code != 204 {
		t.Fatalf("refresh %d", res.Code)
	}
	got := detail(t, a, c, id).Related
	if len(got) != 1 || got[0].Name != "The Animatrix" || got[0].Relation != "similar" {
		t.Fatalf("related %+v", got)
	}
}

func TestDetailShowsOriginalNameOnlyWhenItDiffers(t *testing.T) {
	a := apptest.New(t)
	spirited := provider.Item{ProviderID: "movie/129", MediaType: provider.Movie, Name: "Spirited Away", OriginalName: "千と千尋の神隠し", OriginalLang: "ja", Precision: provider.TBA}
	a.Provider.Add(spirited, matrix)
	c := a.LoginAdmin(t)

	if d := detail(t, a, c, search(t, a, c, "spirited")[0].ID); d.OriginalName != "千と千尋の神隠し" {
		t.Fatalf("original name %q", d.OriginalName)
	}
	if d := detail(t, a, c, search(t, a, c, "the+matrix")[0].ID); d.OriginalName != "" {
		t.Fatalf("original name %q repeats the name", d.OriginalName)
	}
}
