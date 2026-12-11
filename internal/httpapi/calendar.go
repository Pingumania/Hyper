package httpapi

import (
	"fmt"
	"net/http"
	"regexp"

	"hyper/internal/auth"
	"hyper/internal/calendar"
	"hyper/internal/db"
	"hyper/internal/feed"
	"hyper/internal/httperr"
)

// CalendarEntry is one Release in the calendar views.
type CalendarEntry = calendar.Entry

// Agenda is GET /api/calendar/agenda.
type Agenda struct {
	Entries []CalendarEntry `json:"entries"`
	Later   []CalendarEntry `json:"later"`
}

var (
	monthPattern = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)
	yearPattern  = regexp.MustCompile(`^\d{4}$`)
)

// calendarEntries answers a calendar view: it checks the view's own parameter against pattern, then the media type filter.
func (a API) calendarEntries(w http.ResponseWriter, r *http.Request, param string, pattern *regexp.Regexp) ([]CalendarEntry, string, bool) {
	value := r.URL.Query().Get(param)
	if pattern != nil && !pattern.MatchString(value) {
		http.Error(w, param+" is required in the form "+map[string]string{"month": "YYYY-MM", "year": "YYYY"}[param], http.StatusBadRequest)
		return nil, "", false
	}
	mediaType := r.URL.Query().Get("type")
	if !calendar.ValidMediaType(mediaType) {
		http.Error(w, "type must be movie, series or game", http.StatusBadRequest)
		return nil, "", false
	}
	es, err := a.Calendar.Entries(r.Context(), auth.User(r.Context()), calendar.Filter{MediaType: mediaType})
	if err != nil {
		httperr.Internal(w, r, err)
		return nil, "", false
	}
	refs := map[int64][2]string{}
	for i := range es {
		e := &es[i]
		ref, ok := refs[e.ItemID]
		if !ok {
			ref[0], ref[1] = a.Images.Ref(r.Context(), e.ItemID, e.Cover)
			refs[e.ItemID] = ref
		}
		e.Cover, e.CoverBlurhash = ref[0], ref[1]
	}
	return es, value, true
}

func (a API) calendarMonth(w http.ResponseWriter, r *http.Request) {
	if es, month, ok := a.calendarEntries(w, r, "month", monthPattern); ok {
		writeJSON(w, calendar.Month(es, month))
	}
}

func (a API) calendarYear(w http.ResponseWriter, r *http.Request) {
	if es, year, ok := a.calendarEntries(w, r, "year", yearPattern); ok {
		writeJSON(w, calendar.Year(es, year))
	}
}

func (a API) calendarAgenda(w http.ResponseWriter, r *http.Request) {
	if es, _, ok := a.calendarEntries(w, r, "", nil); ok {
		upcoming, later := a.Calendar.Agenda(auth.User(r.Context()), es)
		writeJSON(w, Agenda{upcoming, later})
	}
}

// Feed is POST /api/feed. The URL is shown only here: Hyper keeps just its hash.
type Feed struct {
	URL string `json:"url"`
}

// newFeed creates the user's Feed URL, replacing and revoking any earlier one.
func (a API) newFeed(w http.ResponseWriter, r *http.Request) {
	token, hash := feed.NewToken()
	if err := a.Q.SetFeedTokenHash(r.Context(), db.SetFeedTokenHashParams{FeedTokenHash: hash, ID: auth.User(r.Context()).ID}); err != nil {
		httperr.Internal(w, r, fmt.Errorf("set feed token: %w", err))
		return
	}
	writeJSON(w, Feed{URL: a.PublicURL + "/feed/" + token})
}

// itemCalendar is the "add to calendar" download of one Item's day-precision Releases.
func (a API) itemCalendar(w http.ResponseWriter, r *http.Request) {
	id, ok := itemID(w, r)
	if !ok {
		return
	}
	if err := a.Catalog.EnsureFull(r.Context(), id); err != nil {
		catalogError(w, r, err)
		return
	}
	es, err := a.Calendar.Entries(r.Context(), auth.User(r.Context()), calendar.Filter{ItemID: id})
	if err != nil {
		httperr.Internal(w, r, err)
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="item-%d.ics"`, id))
	feed.Write(w, "Hyper", a.Calendar.Now(), es)
}
