package httpapi

import (
	"net/http"
	"time"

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
	DateChange
}

// ChangeGroup is the Date changes of one Item on one day, as GET /api/changes returns them newest first.
type ChangeGroup struct {
	ItemID    int64  `json:"itemId"`
	MediaType string `json:"mediaType"`
	Name      string `json:"name"`
	Cover     string `json:"cover"`
	// CoverBlurhash is empty until the cover is first loaded.
	CoverBlurhash string   `json:"coverBlurhash"`
	Day           string   `json:"day"`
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
	rows, err := a.Q.ListChanges(r.Context(), db.ListChangesParams{
		UserID: v.userID, Lang: v.lang, Region: v.region,
		Since: a.Catalog.Now().Add(-ChangesWindow).Unix(),
	})
	if err != nil {
		internalError(w, err)
		return
	}
	out := []ChangeGroup{}
	index := map[[2]any]int{}
	for _, c := range rows {
		// shortcut: days are UTC, switch to the user's Time zone once users have one.
		day := time.Unix(c.ChangedAt, 0).UTC().Format(time.DateOnly)
		k := [2]any{c.ItemID, day}
		i, ok := index[k]
		if !ok {
			i = len(out)
			index[k] = i
			g := ChangeGroup{ItemID: c.ItemID, MediaType: c.MediaType, Name: c.Name, Day: day}
			g.Cover, g.CoverBlurhash = a.Images.Ref(r.Context(), c.ItemID, c.Cover)
			out = append(out, g)
		}
		out[i].Changes = append(out[i].Changes, Change{c.Country.String, c.ReleaseType.String, c.Platform.String, c.Region.String,
			DateChange{c.OldDate.String, c.OldPrecision, c.NewDate.String, c.NewPrecision.String, c.ChangedAt}})
	}
	writeJSON(w, out)
}
