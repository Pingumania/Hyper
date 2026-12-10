// Package calendar lists a user's Releases as calendar entries on their Local day.
package calendar

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"

	"hyper/internal/db"
	"hyper/internal/provider"
	"hyper/internal/settings"
)

// Entry is one Release on the calendar.
type Entry struct {
	ItemID      int64  `json:"itemId"`
	Provider    string `json:"-"`
	ProviderID  string `json:"-"`
	MediaType   string `json:"mediaType"`
	Name        string `json:"name"`
	Country     string `json:"country"`
	ReleaseType string `json:"releaseType"`
	Platform    string `json:"platform,omitempty"`
	PlatformID  string `json:"-"`
	Region      string `json:"region,omitempty"`
	Season      *int   `json:"season,omitempty"`
	Episode     *int   `json:"episode,omitempty"`
	// Date is the Local day as YYYY-MM-DD, empty for TBA.
	Date      string `json:"date"`
	Precision string `json:"precision"`
	// Cover is the stored provider URL here; httpapi swaps it for the image route.
	Cover         string `json:"cover"`
	CoverBlurhash string `json:"coverBlurhash"`
}

// Filter narrows Entries; zero values mean every media type and the whole Library.
type Filter struct {
	MediaType string
	// ItemID selects one Item, tracked or not, instead of the Library.
	ItemID int64
}

// ValidMediaType reports whether t is a media type filter value; empty means no filter.
func ValidMediaType(t string) bool {
	switch t {
	case "", provider.Movie, provider.Series, provider.Game:
		return true
	}
	return false
}

type Calendar struct {
	Q        *db.Queries
	Settings settings.Store
	Now      func() time.Time
	// GameRegion maps a Region to the region name of game Releases.
	GameRegion func(country string) string
}

// Entries returns the user's entries sorted by day, TBA last.
func (c Calendar) Entries(ctx context.Context, u db.User, f Filter) ([]Entry, error) {
	region := u.Region.String
	if !u.Region.Valid {
		var err error
		if region, err = c.Settings.Get(ctx, "default_region"); err != nil {
			return nil, err
		}
	}
	lang, instance, err := c.Settings.Language(ctx, u)
	if err != nil {
		return nil, err
	}
	rows, err := c.Q.ListCalendarReleases(ctx, db.ListCalendarReleasesParams{Region: region, GameRegion: c.GameRegion(region), Lang: lang, InstanceLang: instance, ItemID: f.ItemID, UserID: u.ID, MediaType: f.MediaType})
	if err != nil {
		return nil, fmt.Errorf("list calendar releases: %w", err)
	}
	loc := c.Location(u)
	out := make([]Entry, 0, len(rows))
	for _, r := range rows {
		out = append(out, Entry{r.ID, r.Provider, r.ProviderID, r.MediaType, r.Name, r.Country, r.ReleaseType, r.PlatformName, r.Platform, r.Region, IntPtr(r.Season), IntPtr(r.Episode),
			LocalDay(r.Date, r.Precision, AirTime{r.AirZone, r.AirClock}, loc), r.Precision, r.Cover, ""})
	}
	slices.SortFunc(out, func(a, b Entry) int {
		return cmp.Or(compareBool(a.Date == "", b.Date == ""), cmp.Compare(a.Date, b.Date), cmp.Compare(a.Name, b.Name),
			cmp.Compare(a.ItemID, b.ItemID), cmp.Compare(a.Country, b.Country), cmp.Compare(a.ReleaseType, b.ReleaseType), cmp.Compare(a.PlatformID, b.PlatformID), cmp.Compare(a.Region, b.Region),
			cmp.Compare(deref(a.Season), deref(b.Season)), cmp.Compare(deref(a.Episode), deref(b.Episode)))
	})
	return out, nil
}

// IntPtr is nil for NULL, so JSON leaves the field out.
func IntPtr(n sql.NullInt64) *int {
	if !n.Valid {
		return nil
	}
	i := int(n.Int64)
	return &i
}

func deref(p *int) int {
	if p == nil {
		return -1
	}
	return *p
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

// AirTime is when a series' episodes become available on their provider day: an IANA Zone and an HH:MM Clock; empty Zone means unknown.
type AirTime struct{ Zone, Clock string }

// LocalDay is the one place a day-precision date with an Air time shifts to its day in loc; other dates stay as they are.
func LocalDay(date, precision string, air AirTime, loc *time.Location) string {
	if precision != provider.Day || air.Zone == "" {
		return date
	}
	zone, err := time.LoadLocation(air.Zone)
	if err != nil {
		return date
	}
	t, err := time.ParseInLocation(time.DateOnly+" 15:04", date+" "+air.Clock, zone)
	if err != nil {
		return date
	}
	return t.In(loc).Format(time.DateOnly)
}

// Location is the user's Time zone, else the instance time zone: the zone of Now, which main gives as TZ.
func (c Calendar) Location(u db.User) *time.Location {
	if u.TimeZone.Valid {
		if l, err := time.LoadLocation(u.TimeZone.String); err == nil {
			return l
		}
	}
	return c.Now().Location()
}

// Today is the user's current day in their Time zone.
func (c Calendar) Today(u db.User) string {
	return c.Now().In(c.Location(u)).Format(time.DateOnly)
}

// Month keeps day and month precision entries in month (YYYY-MM); month precision ones span it as a banner.
func Month(es []Entry, month string) []Entry {
	return keep(es, func(e Entry) bool {
		return strings.HasPrefix(e.Date, month+"-") && (e.Precision == provider.Day || e.Precision == provider.Month)
	})
}

// Year keeps the dated entries in year (YYYY).
func Year(es []Entry, year string) []Entry {
	return keep(es, func(e Entry) bool { return strings.HasPrefix(e.Date, year+"-") })
}

// Agenda splits the entries not yet past into day and month precision ones and the Later group of quarter, year and TBA ones.
func (c Calendar) Agenda(u db.User, es []Entry) (upcoming, later []Entry) {
	today := c.Today(u)
	upcoming, later = []Entry{}, []Entry{}
	for _, e := range es {
		switch {
		case e.Precision == provider.TBA:
			later = append(later, e)
		case PeriodEnd(e.Date, e.Precision) < today:
		case e.Precision == provider.Day || e.Precision == provider.Month:
			upcoming = append(upcoming, e)
		default:
			later = append(later, e)
		}
	}
	return upcoming, later
}

// PeriodEnd is the last day an imprecise date can mean; such dates are stored as the period's first day.
func PeriodEnd(date, precision string) string {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return date
	}
	switch precision {
	case provider.Month:
		t = t.AddDate(0, 1, -1)
	case provider.Quarter:
		t = t.AddDate(0, 3, -1)
	case provider.Year:
		t = t.AddDate(1, 0, -1)
	}
	return t.Format(time.DateOnly)
}

func keep(es []Entry, ok func(Entry) bool) []Entry {
	out := []Entry{}
	for _, e := range es {
		if ok(e) {
			out = append(out, e)
		}
	}
	return out
}
