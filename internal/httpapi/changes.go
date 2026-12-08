package httpapi

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"hyper/internal/calendar"
	"hyper/internal/db"
)

// ChangesWindow is how far back GET /api/changes reaches.
const ChangesWindow = 30 * 24 * time.Hour

// Change is one Date change of a Release in GET /api/changes.
type Change struct {
	Country     string `json:"country"`
	ReleaseType string `json:"releaseType"`
	Platform    string `json:"platform,omitempty"`
	Region      string `json:"region,omitempty"`
	Season      *int   `json:"season,omitempty"`
	Episode     *int   `json:"episode,omitempty"`
	DateChange
}

// ChangeGroup is the Date changes of one Item on one day, as GET /api/changes returns them newest first. Removed means the Item became Removed that day.
type ChangeGroup struct {
	ItemID    int64  `json:"itemId"`
	MediaType string `json:"mediaType"`
	Name      string `json:"name"`
	Cover     string `json:"cover"`
	// CoverBlurhash is empty until the cover is first loaded.
	CoverBlurhash string   `json:"coverBlurhash"`
	Day           string   `json:"day"`
	Removed       bool     `json:"removed,omitempty"`
	Changes       []Change `json:"changes"`
}

// refresh fetches an Item from its provider now instead of waiting for its sync tier.
func (a API) refresh(w http.ResponseWriter, r *http.Request) {
	id, ok := itemID(w, r)
	if !ok {
		return
	}
	lang, err := a.Settings.Get(r.Context(), "default_language")
	if err != nil {
		internalError(w, err)
		return
	}
	if err := a.Catalog.Refresh(r.Context(), id, lang); err != nil {
		catalogError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a API) changes(w http.ResponseWriter, r *http.Request) {
	v, err := a.view(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	since := a.Catalog.Now().Add(-ChangesWindow).Unix()
	rows, err := a.Q.ListChanges(r.Context(), db.ListChangesParams{UserID: v.userID, Lang: v.lang, Region: v.region, Since: since})
	if err != nil {
		internalError(w, err)
		return
	}
	removed, err := a.Q.ListRemovedChanges(r.Context(), db.ListRemovedChangesParams{UserID: v.userID, Lang: v.lang, Since: since})
	if err != nil {
		internalError(w, err)
		return
	}
	out := []ChangeGroup{}
	index := map[[2]any]int{}
	group := func(itemID int64, mediaType, name, cover string, at int64) *ChangeGroup {
		// shortcut: days are UTC, switch to the user's Time zone once users have one.
		day := time.Unix(at, 0).UTC().Format(time.DateOnly)
		k := [2]any{itemID, day}
		i, ok := index[k]
		if !ok {
			i = len(out)
			index[k] = i
			g := ChangeGroup{ItemID: itemID, MediaType: mediaType, Name: name, Day: day, Changes: []Change{}}
			g.Cover, g.CoverBlurhash = a.Images.Ref(r.Context(), itemID, cover)
			out = append(out, g)
		}
		return &out[i]
	}
	for _, c := range rows {
		g := group(c.ItemID, c.MediaType, c.Name, c.Cover, c.ChangedAt)
		g.Changes = append(g.Changes, Change{c.Country.String, c.ReleaseType.String, c.Platform.String, c.Region.String,
			calendar.IntPtr(c.Season), calendar.IntPtr(c.Episode), DateChange{c.OldDate.String, c.OldPrecision, c.NewDate.String, c.NewPrecision.String, c.ChangedAt}})
	}
	for _, it := range removed {
		group(it.ID, it.MediaType, it.Name, it.Cover, it.RemovedAt).Removed = true
	}
	slices.SortStableFunc(out, func(x, y ChangeGroup) int { return strings.Compare(y.Day, x.Day) })
	writeJSON(w, out)
}
