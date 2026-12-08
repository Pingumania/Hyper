// Package ical builds minimal RFC 5545 iCalendar (.ics) feeds. It only
// implements what Hyper needs: a VCALENDAR of all-day VEVENTs.
package ical

import (
	"strings"
	"time"
	"unicode/utf8"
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

// Build renders events into a full VCALENDAR document stamped with now. calName is used for
// X-WR-CALNAME, which most clients show as the subscribed calendar's name.
// Events whose Date is not YYYY-MM-DD are left out.
func Build(calName string, now time.Time, events []Event) []byte {
	var b strings.Builder
	stamp := now.UTC().Format("20060102T150405Z")

	writeLine(&b, "BEGIN:VCALENDAR")
	writeLine(&b, "VERSION:2.0")
	writeLine(&b, "PRODID:-//hyper//releases//EN")
	writeLine(&b, "CALSCALE:GREGORIAN")
	writeLine(&b, "METHOD:PUBLISH")
	writeLine(&b, "X-WR-CALNAME:"+escapeText(calName))
	writeLine(&b, "X-PUBLISHED-TTL:PT12H")

	for _, ev := range events {
		day, err := time.Parse(time.DateOnly, ev.Date)
		if err != nil {
			continue
		}
		writeLine(&b, "BEGIN:VEVENT")
		writeLine(&b, "UID:"+escapeText(ev.UID)+"@hyper")
		writeLine(&b, "DTSTAMP:"+stamp)
		writeLine(&b, "DTSTART;VALUE=DATE:"+day.Format("20060102"))
		writeLine(&b, "DTEND;VALUE=DATE:"+day.AddDate(0, 0, 1).Format("20060102"))
		writeLine(&b, "SUMMARY:"+escapeText(ev.Summary))
		if ev.Description != "" {
			writeLine(&b, "DESCRIPTION:"+escapeText(ev.Description))
		}
		if ev.URL != "" {
			writeLine(&b, "URL:"+escapeText(ev.URL))
		}
		writeLine(&b, "TRANSP:TRANSPARENT")
		writeLine(&b, "END:VEVENT")
	}

	writeLine(&b, "END:VCALENDAR")
	return []byte(b.String())
}

// escapeText escapes the handful of characters RFC 5545 requires escaping
// in TEXT values: backslash, semicolon, comma, and newlines.
func escapeText(s string) string {
	r := strings.NewReplacer(
		`\`, `\\`,
		`;`, `\;`,
		`,`, `\,`,
		"\r\n", `\n`,
		"\n", `\n`,
	)
	return r.Replace(s)
}

// writeLine appends a CRLF-terminated, RFC 5545 line-folded content line.
// Lines are folded at 75 octets, with continuation lines starting with a
// single space, per the spec.
func writeLine(b *strings.Builder, line string) {
	const maxLineLen = 75
	if len(line) <= maxLineLen {
		b.WriteString(line)
		b.WriteString("\r\n")
		return
	}
	remaining := line
	first := true
	for len(remaining) > 0 {
		limit := maxLineLen
		if !first {
			limit = maxLineLen - 1
		}
		if limit > len(remaining) {
			limit = len(remaining)
		}
		for limit > 0 && limit < len(remaining) && !utf8.RuneStart(remaining[limit]) {
			limit--
		}
		if !first {
			b.WriteString(" ")
		}
		b.WriteString(remaining[:limit])
		b.WriteString("\r\n")
		remaining = remaining[limit:]
		first = false
	}
}

// ContentType is the MIME type calendar clients expect for .ics feeds.
const ContentType = "text/calendar; charset=utf-8"
