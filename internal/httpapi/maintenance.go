package httpapi

import (
	"net/http"

	"hyper/internal/httperr"
)

// Maintenance is what GET /api/maintenance returns: what the sync worker and the caches hold, and which requested work is still running.
type Maintenance struct {
	Tracked int64 `json:"tracked"`
	// SyncedAt is the newest sync of a tracked Item in unix seconds; 0 means none yet.
	SyncedAt int64 `json:"syncedAt"`
	// LibraryDue is how many tracked Items still wait for their sync.
	LibraryDue  int64 `json:"libraryDue"`
	DiscoverDue bool  `json:"discoverDue"`
	ImageBytes  int64 `json:"imageBytes"`
	// Leftovers are Items that nobody tracks, no Discover list holds and no such Item relates to.
	Leftovers    int64 `json:"leftovers"`
	LeftoversDue bool  `json:"leftoversDue"`
}

func (a API) maintenance(w http.ResponseWriter, r *http.Request) {
	m, err := a.Q.GetMaintenance(r.Context(), a.Catalog.Now().Unix())
	if err != nil {
		httperr.Internal(w, r, err)
		return
	}
	writeJSON(w, Maintenance{
		Tracked: m.Tracked, SyncedAt: m.SyncedAt, LibraryDue: m.LibraryDue, DiscoverDue: m.DiscoverDue != 0,
		ImageBytes: m.ImageBytes, Leftovers: m.Leftovers, LeftoversDue: m.LeftoversDue != 0,
	})
}

// maintain runs one action; all but clear-images only mark the work and leave it to the sync worker, which starts right away.
func (a API) maintain(w http.ResponseWriter, r *http.Request) {
	var err error
	switch r.PathValue("action") {
	case "sync-library":
		err = a.Q.SyncLibraryNow(r.Context(), a.Catalog.Now().Unix())
	case "sync-discover":
		err = a.Q.ExpireDiscoverLists(r.Context())
	case "clear-images":
		err = a.Images.Clear(r.Context())
	case "clear-leftovers":
		err = a.Q.ExpireLeftoverItems(r.Context())
	default:
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httperr.Internal(w, r, err)
		return
	}
	select {
	case a.Wake <- struct{}{}:
	default:
	}
	a.maintenance(w, r)
}
