package httpapi

import (
	"fmt"
	"net/http"

	"hyper/internal/calendar"
	"hyper/internal/db"
	"hyper/internal/httperr"
)

// discover serves one stored Discover list (list=upcoming|popular|trending, type=movie|series|game) in list order; the worker fills it.
func (a API) discover(w http.ResponseWriter, r *http.Request) {
	list, mediaType := r.URL.Query().Get("list"), r.URL.Query().Get("type")
	if list != "upcoming" && list != "popular" && list != "trending" {
		http.Error(w, "list must be upcoming, popular or trending", http.StatusBadRequest)
		return
	}
	if mediaType == "" || !calendar.ValidMediaType(mediaType) {
		http.Error(w, "type must be movie, series or game", http.StatusBadRequest)
		return
	}
	v, err := a.view(r.Context())
	if err != nil {
		httperr.Internal(w, r, err)
		return
	}
	ids, err := a.Q.ListDiscoverItemIDs(r.Context(), db.ListDiscoverItemIDsParams{List: list, MediaType: mediaType})
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("list discover items: %w", err))
		return
	}
	rows, err := a.Q.ListItemSummaries(r.Context(), db.ListItemSummariesParams{UserID: v.userID, Region: v.region, Lang: v.lang, InstanceLang: v.instanceLang, Ids: ids})
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("list item summaries: %w", err))
		return
	}
	byID := map[int64]ItemSummary{}
	for _, row := range rows {
		byID[row.ID] = ItemSummary{row.ID, row.MediaType, row.Name, row.Cover, row.PrimaryDate, row.PrimaryPrecision, row.Tracked != 0, "", false}
	}
	out := make([]ItemSummary, 0, len(ids))
	for _, id := range ids {
		out = append(out, a.withImage(r.Context(), byID[id]))
	}
	writeJSON(w, out)
}
