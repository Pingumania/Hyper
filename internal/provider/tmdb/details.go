package tmdb

import (
	"cmp"
	"context"
	"errors"
	"net/url"
	"slices"
	"strconv"

	"hyper/internal/provider"
)

// appended are the sub-requests a movie or series fetch adds through append_to_response.
const appended = "credits,videos,images,keywords,similar"

type named struct {
	Name string `json:"name"`
}

// extras are the parts of a movie or series response that become Details.
type extras struct {
	Homepage        string  `json:"homepage"`
	VoteAverage     float64 `json:"vote_average"`
	VoteCount       int     `json:"vote_count"`
	SpokenLanguages []struct {
		EnglishName string `json:"english_name"`
	} `json:"spoken_languages"`
	ProductionCompanies []named `json:"production_companies"`
	Credits             struct {
		Cast []struct {
			Name, Character string
			ProfilePath     string `json:"profile_path"`
		}
		Crew []struct{ Name, Job string }
	} `json:"credits"`
	Videos struct {
		Results []struct{ Name, Key, Site, Type string }
	} `json:"videos"`
	Images struct {
		Backdrops []struct {
			FilePath string `json:"file_path"`
		} `json:"backdrops"`
	} `json:"images"`
	// Keywords holds movie keywords in Keywords and series keywords in Results.
	Keywords struct {
		Keywords []named `json:"keywords"`
		Results  []named `json:"results"`
	} `json:"keywords"`
}

// maxCredits caps cast and crew, which run into hundreds for long series.
const maxCredits = 20

// crewJobs are the crew jobs worth showing; the rest of a credits list is department staff.
var crewJobs = map[string]bool{
	"Director": true, "Screenplay": true, "Writer": true, "Novel": true, "Story": true, "Producer": true, "Executive Producer": true,
	"Original Music Composer": true, "Director of Photography": true, "Editor": true,
}

// details builds the Details shared by movies and series; path is the TMDB page path such as movie/603.
func (e extras) details(path, imdbID string) provider.Details {
	var d provider.Details
	for _, l := range e.SpokenLanguages {
		d.Languages = append(d.Languages, l.EnglishName)
	}
	for _, c := range e.ProductionCompanies {
		d.Studios = append(d.Studios, c.Name)
	}
	for _, c := range e.Credits.Cast[:min(len(e.Credits.Cast), maxCredits)] {
		credit := provider.Credit{Name: c.Name, Role: c.Character}
		if c.ProfilePath != "" {
			credit.Image = photoURL + c.ProfilePath
		}
		d.Cast = append(d.Cast, credit)
	}
	for _, c := range e.Credits.Crew {
		if crewJobs[c.Job] && len(d.Crew) < maxCredits {
			d.Crew = append(d.Crew, provider.Credit{Name: c.Name, Role: c.Job})
		}
	}
	for _, v := range e.Videos.Results {
		switch v.Site {
		case "YouTube":
			d.Videos = append(d.Videos, provider.Video{Name: v.Name, Type: v.Type, URL: "https://www.youtube.com/watch?v=" + url.QueryEscape(v.Key), Thumbnail: "https://i.ytimg.com/vi/" + url.PathEscape(v.Key) + "/hqdefault.jpg"})
		case "Vimeo":
			d.Videos = append(d.Videos, provider.Video{Name: v.Name, Type: v.Type, URL: "https://vimeo.com/" + url.PathEscape(v.Key)})
		}
	}
	for _, b := range e.Images.Backdrops[:min(len(e.Images.Backdrops), maxCredits)] {
		d.Artwork = append(d.Artwork, imageURL+b.FilePath)
	}
	if e.VoteCount > 0 {
		d.Ratings = []provider.Rating{{Source: "TMDB", Score: e.VoteAverage * 10, Count: e.VoteCount}}
	}
	d.Links = []provider.Link{{Name: "TMDB", URL: "https://www.themoviedb.org/" + path}}
	if imdbID != "" {
		d.Links = append(d.Links, provider.Link{Name: "IMDb", URL: "https://www.imdb.com/title/" + imdbID})
	}
	if e.Homepage != "" {
		d.Links = append(d.Links, provider.Link{Name: "Official site", URL: e.Homepage})
	}
	d.Links = append(d.Links, provider.Link{Name: "Where to watch", URL: "https://www.themoviedb.org/" + path + "/watch"})
	return d
}

func (e extras) keywords() []string {
	var out []string
	for _, k := range append(e.Keywords.Keywords, e.Keywords.Results...) {
		out = append(out, k.Name)
	}
	return out
}

// ageRatings keeps the first non-empty certification per country.
func (rd releaseDates) ageRatings() []provider.AgeRating {
	var out []provider.AgeRating
	for _, c := range rd.Results {
		for _, d := range c.Dates {
			if d.Certification != "" {
				out = append(out, provider.AgeRating{System: c.Country, Rating: d.Certification})
				break
			}
		}
	}
	return out
}

// collection lists the other movies of a movie's collection as prequels and sequels by release date; a collection TMDB no longer has lists none.
func (c *Client) collection(ctx context.Context, m movie, lang string) ([]provider.Related, error) {
	if m.Collection == nil {
		return nil, nil
	}
	var col struct {
		Parts []movie `json:"parts"`
	}
	err := c.get(ctx, "/3/collection/"+strconv.Itoa(m.Collection.ID), url.Values{"language": {lang}}, &col)
	if errors.Is(err, provider.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// Undated parts sort last, as unreleased sequels.
	slices.SortStableFunc(col.Parts, func(a, b movie) int {
		if (a.ReleaseDate == "") != (b.ReleaseDate == "") {
			return cmp.Compare(len(b.ReleaseDate), len(a.ReleaseDate))
		}
		return cmp.Compare(a.ReleaseDate, b.ReleaseDate)
	})
	var out []provider.Related
	for _, p := range col.Parts {
		if p.ID == m.ID {
			continue
		}
		rel := provider.Sequel
		if p.ReleaseDate != "" && m.ReleaseDate != "" && p.ReleaseDate < m.ReleaseDate {
			rel = provider.Prequel
		}
		out = append(out, provider.Related{Relation: rel, Item: p.item()})
	}
	return out, nil
}
