package igdb

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"hyper/internal/provider"
)

const imageURL = "https://images.igdb.com/igdb/image/upload/"

// expanded is an IGDB reference expanded into an object; a bare ID, which IGDB returns for a field the query did not expand, leaves it zero.
type expanded[T any] struct {
	V  T
	Ok bool
}

func (e *expanded[T]) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || b[0] != '{' {
		return nil
	}
	e.Ok = true
	return json.Unmarshal(b, &e.V)
}

// list is a list of expanded references; bare IDs are skipped.
type list[T any] []T

func (l *list[T]) UnmarshalJSON(b []byte) error {
	var raw []json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	for _, r := range raw {
		if len(r) == 0 || r[0] != '{' {
			continue
		}
		var v T
		if err := json.Unmarshal(r, &v); err != nil {
			return err
		}
		*l = append(*l, v)
	}
	return nil
}

type named struct {
	Name string `json:"name"`
}

type image struct {
	ImageID string `json:"image_id"`
}

func (i image) url(size string) string { return imageURL + "t_" + size + "/" + i.ImageID + ".jpg" }

type gameDetails struct {
	game
	Genres             list[named] `json:"genres"`
	Themes             list[named] `json:"themes"`
	Keywords           list[named] `json:"keywords"`
	GameModes          list[named] `json:"game_modes"`
	PlayerPerspectives list[named] `json:"player_perspectives"`
	GameEngines        list[named] `json:"game_engines"`
	MultiplayerModes   list[struct {
		Platform       int  `json:"platform"`
		OnlineMax      int  `json:"onlinemax"`
		OfflineMax     int  `json:"offlinemax"`
		OnlineCoopMax  int  `json:"onlinecoopmax"`
		OfflineCoopMax int  `json:"offlinecoopmax"`
		OnlineCoop     bool `json:"onlinecoop"`
		OfflineCoop    bool `json:"offlinecoop"`
		LANCoop        bool `json:"lancoop"`
		Splitscreen    bool `json:"splitscreen"`
		DropIn         bool `json:"dropin"`
	}] `json:"multiplayer_modes"`
	LanguageSupports list[struct {
		Language expanded[named] `json:"language"`
	}] `json:"language_supports"`
	InvolvedCompanies list[struct {
		Company   expanded[named] `json:"company"`
		Developer bool            `json:"developer"`
		Publisher bool            `json:"publisher"`
	}] `json:"involved_companies"`
	Videos list[struct {
		Name    string `json:"name"`
		VideoID string `json:"video_id"`
	}] `json:"videos"`
	Screenshots list[image] `json:"screenshots"`
	Artworks    list[image] `json:"artworks"`
	AgeRatings  list[struct {
		Organization   expanded[named] `json:"organization"`
		RatingCategory expanded[struct {
			Rating string `json:"rating"`
		}] `json:"rating_category"`
	}] `json:"age_ratings"`
	Websites list[struct {
		URL  string `json:"url"`
		Type expanded[struct {
			Type string `json:"type"`
		}] `json:"type"`
	}] `json:"websites"`
	Rating                float64 `json:"rating"`
	RatingCount           int     `json:"rating_count"`
	AggregatedRating      float64 `json:"aggregated_rating"`
	AggregatedRatingCount int     `json:"aggregated_rating_count"`
	URL                   string  `json:"url"`

	DLCs                 list[game] `json:"dlcs"`
	Expansions           list[game] `json:"expansions"`
	StandaloneExpansions list[game] `json:"standalone_expansions"`
	Remakes              list[game] `json:"remakes"`
	Remasters            list[game] `json:"remasters"`
	Ports                list[game] `json:"ports"`
	SimilarGames         list[game] `json:"similar_games"`
	Franchises           list[struct {
		Games list[game] `json:"games"`
	}] `json:"franchises"`
}

// relatedFields are what a related game needs to be stored shallow.
var relatedFields = "name,cover.image_id,hypes,total_rating_count,release_dates." + strings.ReplaceAll(releaseFields, ",", ",release_dates.")

func expand(prefix, fields string) string {
	return prefix + "." + strings.ReplaceAll(fields, ",", ","+prefix+".")
}

// detailFields expands the references a full fetch shows, on top of fields *.
var detailFields = strings.Join([]string{
	"cover.image_id", "genres.name", "themes.name", "keywords.name", "game_modes.name", "player_perspectives.name", "game_engines.name",
	"multiplayer_modes.*", "language_supports.language.name", "involved_companies.company.name", "involved_companies.developer", "involved_companies.publisher",
	"videos.name", "videos.video_id", "screenshots.image_id", "artworks.image_id",
	"age_ratings.organization.name", "age_ratings.rating_category.rating", "websites.url", "websites.type.type",
	expand("dlcs", relatedFields), expand("expansions", relatedFields), expand("standalone_expansions", relatedFields),
	expand("remakes", relatedFields), expand("remasters", relatedFields), expand("ports", relatedFields),
	expand("similar_games", relatedFields), expand("franchises.games", relatedFields),
}, ",")

func names(l list[named]) []string {
	var out []string
	for _, n := range l {
		out = append(out, n.Name)
	}
	return out
}

func (g gameDetails) details() provider.Details {
	d := provider.Details{
		Themes: names(g.Themes), GameModes: names(g.GameModes), Perspectives: names(g.PlayerPerspectives), Engines: names(g.GameEngines),
	}
	for _, m := range g.MultiplayerModes {
		d.Multiplayer = append(d.Multiplayer, provider.Multiplayer{
			Platform: platformName(m.Platform), OnlineMax: m.OnlineMax, OfflineMax: m.OfflineMax, OnlineCoopMax: m.OnlineCoopMax, OfflineCoopMax: m.OfflineCoopMax,
			OnlineCoop: m.OnlineCoop, OfflineCoop: m.OfflineCoop, LANCoop: m.LANCoop, Splitscreen: m.Splitscreen, DropIn: m.DropIn,
		})
	}
	// IGDB lists a language once per kind of support: audio, subtitles, interface.
	for _, l := range g.LanguageSupports {
		if l.Language.Ok && !slices.Contains(d.Languages, l.Language.V.Name) {
			d.Languages = append(d.Languages, l.Language.V.Name)
		}
	}
	for _, c := range g.InvolvedCompanies {
		if c.Developer {
			d.Developers = append(d.Developers, c.Company.V.Name)
		}
		if c.Publisher {
			d.Publishers = append(d.Publishers, c.Company.V.Name)
		}
	}
	for _, v := range g.Videos {
		d.Videos = append(d.Videos, provider.Video{Name: v.Name, URL: "https://www.youtube.com/watch?v=" + v.VideoID, Thumbnail: "https://i.ytimg.com/vi/" + v.VideoID + "/hqdefault.jpg"})
	}
	for _, s := range g.Screenshots {
		d.Screenshots = append(d.Screenshots, s.url("screenshot_big"))
	}
	for _, a := range g.Artworks {
		d.Artwork = append(d.Artwork, a.url("1080p"))
	}
	for _, a := range g.AgeRatings {
		if a.Organization.Ok && a.RatingCategory.Ok {
			d.AgeRatings = append(d.AgeRatings, provider.AgeRating{System: a.Organization.V.Name, Rating: a.RatingCategory.V.Rating})
		}
	}
	if g.RatingCount > 0 {
		d.Ratings = append(d.Ratings, provider.Rating{Source: "IGDB", Score: g.Rating, Count: g.RatingCount})
	}
	if g.AggregatedRatingCount > 0 {
		d.Ratings = append(d.Ratings, provider.Rating{Source: "Critics", Score: g.AggregatedRating, Count: g.AggregatedRatingCount})
	}
	if g.URL != "" {
		d.Links = append(d.Links, provider.Link{Name: "IGDB", URL: g.URL})
	}
	for _, w := range g.Websites {
		name := w.Type.V.Type
		if name == "" {
			name = "Website"
		}
		d.Links = append(d.Links, provider.Link{Name: name, URL: w.URL})
	}
	return d
}

func (g gameDetails) related() []provider.Related {
	var out []provider.Related
	add := func(rel string, games list[game]) {
		for _, r := range games {
			if r.ID != g.ID {
				out = append(out, provider.Related{Relation: rel, Item: r.item(releases(r.ReleaseDates))})
			}
		}
	}
	add(provider.DLC, g.DLCs)
	add(provider.Expansion, g.Expansions)
	add(provider.Expansion, g.StandaloneExpansions)
	add(provider.Remake, g.Remakes)
	add(provider.Remaster, g.Remasters)
	add(provider.Port, g.Ports)
	for _, f := range g.Franchises {
		add(provider.Franchise, f.Games)
	}
	add(provider.Similar, g.SimilarGames)
	return out
}

func (c *Client) timeToBeat(ctx context.Context, id int) (*provider.TimeToBeat, error) {
	var res []provider.TimeToBeat
	if err := c.post(ctx, "game_time_to_beats", fmt.Sprintf("fields hastily,normally,completely; where game_id = %d;", id), &res); err != nil {
		return nil, err
	}
	if len(res) == 0 || res[0] == (provider.TimeToBeat{}) {
		return nil, nil
	}
	return &res[0], nil
}
