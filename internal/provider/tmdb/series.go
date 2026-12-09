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
	Genres       []struct {
		Name string `json:"name"`
	} `json:"genres"`
	Seasons []struct {
		Number int `json:"season_number"`
	} `json:"seasons"`
	Networks []struct {
		ID int `json:"id"`
	} `json:"networks"`
	OriginCountry []string `json:"origin_country"`
}

// seriesStatuses maps the TMDB series status values seen in recorded responses.
// shortcut: other values (TMDB also has Canceled, In Production, Planned) are unknown status, map them once recorded.
var seriesStatuses = map[string]string{"Returning Series": provider.Returning, "Ended": provider.Ended}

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
		it.Cover = imageURL + s.PosterPath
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
	if err := c.get(ctx, "/3/tv/"+id, url.Values{"language": {lang}}, &s); err != nil {
		return provider.Item{}, err
	}
	it := s.item()
	for _, g := range s.Genres {
		it.Genres = append(it.Genres, g.Name)
	}
	for _, sn := range s.Seasons {
		if slices.Contains(skip, sn.Number) {
			continue
		}
		var season struct {
			Episodes []struct {
				Season  int    `json:"season_number"`
				Episode int    `json:"episode_number"`
				AirDate string `json:"air_date"`
			} `json:"episodes"`
		}
		if err := c.get(ctx, "/3/tv/"+id+"/season/"+strconv.Itoa(sn.Number), url.Values{"language": {lang}}, &season); err != nil {
			return provider.Item{}, err
		}
		for _, e := range season.Episodes {
			r := provider.Release{Season: e.Season, Episode: e.Episode, Date: day(e.AirDate), Precision: provider.Day}
			if r.Date == "" {
				r.Precision = provider.TBA
			}
			it.Releases = append(it.Releases, r)
		}
	}
	return it, nil
}
