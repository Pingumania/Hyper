package tmdb

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"hyper/internal/provider"
)

type series struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	OriginalName string  `json:"original_name"`
	OriginalLang string  `json:"original_language"`
	Overview     string  `json:"overview"`
	Tagline      string  `json:"tagline"`
	PosterPath   string  `json:"poster_path"`
	FirstAirDate string  `json:"first_air_date"`
	Status       string  `json:"status"`
	Popularity   float64 `json:"popularity"`
	Genres       []named `json:"genres"`
	Seasons      []struct {
		Number int `json:"season_number"`
	} `json:"seasons"`
	CreatedBy []named `json:"created_by"`
	Networks  []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"networks"`
	OriginCountry  []string `json:"origin_country"`
	EpisodeRunTime []int    `json:"episode_run_time"`
	LastEpisode    *struct {
		Runtime int `json:"runtime"`
	} `json:"last_episode_to_air"`
	ExternalIDs struct {
		ImdbID string `json:"imdb_id"`
		TvdbID int    `json:"tvdb_id"`
	} `json:"external_ids"`
	ContentRatings struct {
		Results []struct {
			Country string `json:"iso_3166_1"`
			Rating  string `json:"rating"`
		} `json:"results"`
	} `json:"content_ratings"`
	Similar struct {
		Results []series `json:"results"`
	} `json:"similar"`
	listed
	extras
}

func (s series) details() provider.Details {
	d := s.extras.details("tv/"+strconv.Itoa(s.ID), s.ExternalIDs.ImdbID)
	if s.ExternalIDs.TvdbID != 0 {
		d.Links = append(d.Links, provider.Link{Name: "TheTVDB", URL: "https://thetvdb.com/dereferrer/series/" + strconv.Itoa(s.ExternalIDs.TvdbID)})
	}
	// TMDB leaves episode_run_time empty for most series; the latest episode's runtime stands in.
	if len(s.EpisodeRunTime) > 0 {
		d.Runtime = s.EpisodeRunTime[0]
	} else if s.LastEpisode != nil {
		d.Runtime = s.LastEpisode.Runtime
	}
	for _, c := range s.CreatedBy {
		d.Creators = append(d.Creators, c.Name)
	}
	for _, n := range s.Networks {
		d.Networks = append(d.Networks, n.Name)
	}
	for _, r := range s.ContentRatings.Results {
		if r.Rating != "" {
			d.AgeRatings = append(d.AgeRatings, provider.AgeRating{System: r.Country, Rating: r.Rating})
		}
	}
	return d
}

// seriesStatuses maps TMDB's documented series statuses; a series still to air counts as returning.
var seriesStatuses = map[string]string{
	"Returning Series": provider.Returning, "In Production": provider.Returning, "Planned": provider.Returning, "Pilot": provider.Returning,
	"Ended": provider.Ended, "Canceled": provider.Ended,
}

func (s series) item() provider.Item {
	it := provider.Item{
		ProviderID:   "tv/" + strconv.Itoa(s.ID),
		MediaType:    provider.Series,
		Name:         s.Name,
		OriginalName: s.OriginalName,
		OriginalLang: s.OriginalLang,
		Summary:      s.Overview,
		Tagline:      s.Tagline,
		Date:         day(s.FirstAirDate),
		Precision:    provider.Day,
		SeriesStatus: seriesStatuses[s.Status],
		Popularity:   s.Popularity,
	}
	if s.PosterPath != "" {
		it.Cover = coverURL + s.PosterPath
	}
	var networks []int
	for _, n := range s.Networks {
		networks = append(networks, n.ID)
	}
	a := lookupAirTime(networks, s.OriginCountry)
	it.AirZone, it.AirClock = a.zone, a.clock
	if it.Date == "" {
		it.Precision = provider.TBA
	}
	return it
}

// day is the YYYY-MM-DD part of a TMDB date, empty when there is none.
func day(s string) string {
	if len(s) < 10 {
		return ""
	}
	return s[:10]
}

func (c *Client) FetchSeries(ctx context.Context, providerID, lang string, skip []int) (provider.Item, error) {
	id, ok := strings.CutPrefix(providerID, "tv/")
	if !ok {
		return provider.Item{}, fmt.Errorf("tmdb fetch %q: %w", providerID, provider.ErrNotFound)
	}
	var s series
	if err := c.get(ctx, "/3/tv/"+id, detailQuery(lang, appended+",external_ids,content_ratings"), &s); err != nil {
		return provider.Item{}, err
	}
	it := s.item()
	for _, g := range s.Genres {
		it.Genres = append(it.Genres, g.Name)
	}
	it.Keywords = s.keywords()
	it.Details = s.details()
	for _, sim := range s.Similar.Results {
		it.Related = append(it.Related, provider.Related{Relation: provider.Similar, Item: sim.item()})
	}
	for _, sn := range s.Seasons {
		if slices.Contains(skip, sn.Number) {
			continue
		}
		var season struct {
			Episodes []struct {
				Season  int    `json:"season_number"`
				Episode int    `json:"episode_number"`
				Name    string `json:"name"`
				AirDate string `json:"air_date"`
			} `json:"episodes"`
		}
		if err := c.get(ctx, "/3/tv/"+id+"/season/"+strconv.Itoa(sn.Number), url.Values{"language": {lang}}, &season); err != nil {
			return provider.Item{}, err
		}
		for _, e := range season.Episodes {
			r := provider.Release{Season: e.Season, Episode: e.Episode, Name: e.Name, Date: day(e.AirDate), Precision: provider.Day}
			if r.Date == "" {
				r.Precision = provider.TBA
			}
			it.Releases = append(it.Releases, r)
		}
	}
	return it, nil
}
