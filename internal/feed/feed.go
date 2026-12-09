// Package feed serves each user's Feed: the day-precision Releases of their Library as an iCalendar.
package feed

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"hyper/internal/calendar"
	"hyper/internal/db"
	"hyper/internal/ical"
	"hyper/internal/provider"
)

type Feed struct {
	Q        *db.Queries
	Calendar calendar.Calendar
}

// NewToken returns a Feed token for the URL and the hash to store in its place.
func NewToken() (token string, hash []byte) {
	token = rand.Text()
	return token, hashToken(token)
}

func hashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

// ServeHTTP answers GET /feed/{token} with an optional ?type= media type filter.
func (f Feed) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	mediaType := r.URL.Query().Get("type")
	if !calendar.ValidMediaType(mediaType) {
		http.Error(w, "type must be movie, series or game", http.StatusBadRequest)
		return
	}
	u, err := f.Q.GetUserByFeedTokenHash(r.Context(), hashToken(r.PathValue("token")))
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "feed not found", http.StatusNotFound)
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}
	es, err := f.Calendar.Entries(r.Context(), u, calendar.Filter{MediaType: mediaType})
	if err != nil {
		internalError(w, err)
		return
	}
	Write(w, "Hyper", f.Calendar.Now(), es)
}

// Write sends the day-precision entries as all-day events whose UIDs derive from the Release key, so calendar apps update them in place.
func Write(w http.ResponseWriter, name string, now time.Time, es []calendar.Entry) {
	var events []ical.Event
	for _, e := range es {
		// A shallow date is no Release, so it has no stable UID.
		if e.Precision != provider.Day || e.ReleaseType == "" && e.PlatformID == "" && e.Episode == nil {
			continue
		}
		uid := []string{e.Provider, e.ProviderID}
		summary := e.Name
		if e.ReleaseType != "" {
			uid = append(uid, e.Country, e.ReleaseType)
			summary += " (" + e.ReleaseType + ", " + e.Country + ")"
		}
		if e.PlatformID != "" {
			uid = append(uid, e.PlatformID, e.Region)
			summary += " (" + e.Platform + ", " + e.Region + ")"
		}
		if e.Episode != nil {
			uid = append(uid, strconv.Itoa(*e.Season), strconv.Itoa(*e.Episode))
			summary += fmt.Sprintf(" S%02dE%02d", *e.Season, *e.Episode)
		}
		events = append(events, ical.Event{UID: strings.Join(uid, ":"), Summary: summary, Date: e.Date})
	}
	w.Header().Set("Content-Type", ical.ContentType)
	if _, err := w.Write(ical.Build(name, now, events)); err != nil {
		slog.Error("write feed", "err", err)
	}
}

func internalError(w http.ResponseWriter, err error) {
	slog.Error("feed", "err", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
