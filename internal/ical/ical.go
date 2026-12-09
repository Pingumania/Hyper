// Package ical builds the iCalendar (.ics) document of all-day events that Feeds serve.
package ical

import (
	"time"

	ics "github.com/arran4/golang-ical"
)

// Event is one all-day calendar entry.
type Event struct {
	UID         string
	Summary     string
	Description string
	URL         string
	// Date is the day as YYYY-MM-DD, rendered as an all-day event.
	Date string
}

// Build renders events stamped with now into a calendar named calName, leaving out events whose Date is not YYYY-MM-DD.
func Build(calName string, now time.Time, events []Event) []byte {
	cal := ics.NewCalendarFor("hyper")
	cal.SetProductId("-//hyper//releases//EN")
	cal.SetCalscale("GREGORIAN")
	cal.SetMethod(ics.MethodPublish)
	cal.SetXWRCalName(calName)
	cal.SetXPublishedTTL("PT12H")
	for _, ev := range events {
		day, err := time.Parse(time.DateOnly, ev.Date)
		if err != nil {
			continue
		}
		e := cal.AddEvent(ev.UID + "@hyper")
		e.SetDtStampTime(now)
		e.SetAllDayStartAt(day)
		e.SetAllDayEndAt(day.AddDate(0, 0, 1))
		e.SetSummary(ev.Summary)
		if ev.Description != "" {
			e.SetDescription(ev.Description)
		}
		if ev.URL != "" {
			e.SetURL(ev.URL)
		}
		e.SetProperty(ics.ComponentPropertyTransp, "TRANSPARENT")
	}
	return []byte(cal.Serialize(ics.WithNewLineWindows))
}

// ContentType is the MIME type calendar clients expect for .ics feeds.
const ContentType = "text/calendar; charset=utf-8"
