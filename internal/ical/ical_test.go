package ical

import (
	"strings"
	"testing"
	"time"
)

func TestBuildFoldsLongLinesOnRuneBoundaries(t *testing.T) {
	summary := strings.Repeat("ä", 50)
	out := string(Build("Hyper", time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC), []Event{
		{UID: "a", Summary: summary, Date: "2026-12-31"},
		{UID: "skipped", Summary: "no day", Date: ""},
	}))

	for _, line := range strings.Split(out, "\r\n") {
		if len(line) > 75 {
			t.Fatalf("line longer than 75 octets: %q", line)
		}
	}
	if unfolded := strings.ReplaceAll(out, "\r\n ", ""); !strings.Contains(unfolded, "SUMMARY:"+summary+"\r\n") {
		t.Fatalf("summary lost in folding:\n%s", out)
	}
	if !strings.Contains(out, "DTSTART;VALUE=DATE:20261231\r\nDTEND;VALUE=DATE:20270101\r\n") || strings.Contains(out, "skipped") {
		t.Fatalf("events:\n%s", out)
	}
}
