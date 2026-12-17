package tmdb_test

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"hyper/internal/provider"
)

type relation struct{ relation, providerID, name, date string }

func relations(it provider.Item) []relation {
	var out []relation
	for _, r := range it.Related {
		out = append(out, relation{r.Relation, r.Item.ProviderID, r.Item.Name, r.Item.Date})
	}
	return out
}

func TestFetchMovieDetailsRecorded(t *testing.T) {
	it, err := replay(t, "testdata").Fetch(context.Background(), "movie/597", "en")
	if err != nil {
		t.Fatal(err)
	}
	d := it.Details
	if !slices.Contains(d.AgeRatings, provider.AgeRating{System: "US", Rating: "PG-13"}) || !slices.Contains(d.AgeRatings, provider.AgeRating{System: "DE", Rating: "12"}) {
		t.Errorf("age ratings %+v", d.AgeRatings)
	}
	for _, a := range d.AgeRatings {
		if a.Rating == "" {
			t.Errorf("empty age rating %+v", a)
		}
	}
	if !slices.Equal(d.Languages, []string{"English", "French", "German", "Swedish", "Italian", "Russian"}) {
		t.Errorf("languages %v", d.Languages)
	}
	if !slices.Equal(d.Studios, []string{"Paramount Pictures", "20th Century Fox", "Lightstorm Entertainment", "Baja Studios"}) {
		t.Errorf("studios %v", d.Studios)
	}
	if !reflect.DeepEqual(d.Ratings, []provider.Rating{{Source: "TMDB", Score: 79, Count: 28217}}) {
		t.Errorf("ratings %+v", d.Ratings)
	}
	wantLinks := []provider.Link{
		{Name: "TMDB", URL: "https://www.themoviedb.org/movie/597"},
		{Name: "IMDb", URL: "https://www.imdb.com/title/tt0120338"},
		{Name: "Official site", URL: "https://www.paramountmovies.com/movies/titanic"},
		{Name: "Where to watch", URL: "https://www.themoviedb.org/movie/597/watch"},
	}
	if !reflect.DeepEqual(d.Links, wantLinks) {
		t.Errorf("links %+v", d.Links)
	}
	if it.Related != nil {
		t.Errorf("related %+v", it.Related)
	}
}

func TestFetchMovieMissingCollectionKeepsMovie(t *testing.T) {
	// The recorded Matrix belongs to collection 2344, which is not recorded.
	it, err := replay(t, "testdata").Fetch(context.Background(), "movie/603", "en")
	if err != nil || it.Name != "The Matrix" || it.Related != nil {
		t.Fatalf("%v %+v", err, it.Related)
	}
}

func TestFetchMovieDetailsHandmade(t *testing.T) {
	it, err := replay(t, "testdata/handmade", "testdata").Fetch(context.Background(), "movie/603", "en")
	if err != nil {
		t.Fatal(err)
	}
	d := it.Details
	if !reflect.DeepEqual(d.Cast, []provider.Credit{
		{Name: "Keanu Reeves", Role: "Thomas A. Anderson / Neo", Image: "https://image.tmdb.org/t/p/h632/4D0PpNI0kmP58hgrwGC3wCjxhnm.jpg"},
		{Name: "Laurence Fishburne", Role: "Morpheus", Image: "https://image.tmdb.org/t/p/h632/iwx7h0AfUNoYNFmJYQrsWjSsYK7.jpg"},
	}) {
		t.Errorf("cast %+v", d.Cast)
	}
	if !reflect.DeepEqual(d.Crew, []provider.Credit{{Name: "Lana Wachowski", Role: "Director"}, {Name: "Lilly Wachowski", Role: "Director"}, {Name: "Joel Silver", Role: "Producer"}}) {
		t.Errorf("crew %+v", d.Crew)
	}
	wantVideos := []provider.Video{
		{Name: "Official Trailer", Type: "Trailer", URL: "https://www.youtube.com/watch?v=vKQi3bBA1y8", Thumbnail: "https://i.ytimg.com/vi/vKQi3bBA1y8/hqdefault.jpg"},
		{Name: "Behind the scenes", Type: "Behind the Scenes", URL: "https://vimeo.com/123456"},
	}
	if !reflect.DeepEqual(d.Videos, wantVideos) {
		t.Errorf("videos %+v", d.Videos)
	}
	if !slices.Equal(d.Artwork, []string{"https://image.tmdb.org/t/p/original/fNG7i7RqMErkcqhohV2a6cV1Ehy.jpg"}) {
		t.Errorf("artwork %v", d.Artwork)
	}
	if !slices.Equal(it.Keywords, []string{"artificial intelligence (a.i.)", "dystopia"}) {
		t.Errorf("keywords %v", it.Keywords)
	}
	want := []relation{
		{provider.Sequel, "movie/604", "The Matrix Reloaded", "2003-05-15"},
		{provider.Sequel, "movie/624860", "The Matrix Resurrections", "2021-12-16"},
		{provider.Similar, "movie/1857", "Reign of Fire", "2002-07-12"},
	}
	if got := relations(it); !reflect.DeepEqual(got, want) {
		t.Errorf("related %+v", got)
	}
	if r := it.Related[0].Item; r.MediaType != provider.Movie || r.Precision != provider.Day || r.Cover == "" {
		t.Errorf("related item %+v", r)
	}
}

func TestFetchSeriesDetailsRecorded(t *testing.T) {
	it, err := replay(t, "testdata").Fetch(context.Background(), "tv/66732", "en")
	if err != nil {
		t.Fatal(err)
	}
	d := it.Details
	if d.Runtime != 129 || !slices.Equal(d.Creators, []string{"Ross Duffer", "Matt Duffer"}) || !slices.Equal(d.Networks, []string{"Netflix"}) {
		t.Errorf("details %+v", d)
	}
	if len(d.Ratings) != 1 || d.Ratings[0].Source != "TMDB" || d.Ratings[0].Count == 0 {
		t.Errorf("ratings %+v", d.Ratings)
	}
}

func TestFetchSeriesDetailsHandmade(t *testing.T) {
	it, err := replay(t, "testdata/handmade", "testdata").Fetch(context.Background(), "tv/1396", "en")
	if err != nil {
		t.Fatal(err)
	}
	d := it.Details
	if d.Runtime != 56 || !slices.Equal(d.Creators, []string{"Vince Gilligan"}) || !slices.Equal(d.Networks, []string{"AMC"}) {
		t.Errorf("details %+v", d)
	}
	if !reflect.DeepEqual(d.Cast, []provider.Credit{{Name: "Bryan Cranston", Role: "Walter White", Image: "https://image.tmdb.org/t/p/h632/7Jahy5LZX2Fo8fGJltMreAI49hC.jpg"}}) || len(d.Videos) != 1 || len(d.Artwork) != 1 {
		t.Errorf("cast/videos/artwork %+v %+v %v", d.Cast, d.Videos, d.Artwork)
	}
	if !reflect.DeepEqual(d.AgeRatings, []provider.AgeRating{{System: "US", Rating: "TV-MA"}, {System: "DE", Rating: "16"}}) {
		t.Errorf("age ratings %+v", d.AgeRatings)
	}
	if !slices.Contains(d.Links, provider.Link{Name: "IMDb", URL: "https://www.imdb.com/title/tt0903747"}) ||
		!slices.Contains(d.Links, provider.Link{Name: "TheTVDB", URL: "https://thetvdb.com/dereferrer/series/81189"}) {
		t.Errorf("links %+v", d.Links)
	}
	if !slices.Equal(it.Keywords, []string{"drug dealer"}) {
		t.Errorf("keywords %v", it.Keywords)
	}
	if got := relations(it); !reflect.DeepEqual(got, []relation{{provider.Similar, "tv/60059", "Better Call Saul", "2015-02-08"}}) {
		t.Errorf("related %+v", got)
	}
	if len(it.Releases) == 0 {
		t.Error("no episodes")
	}
}
