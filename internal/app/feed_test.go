package app_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"hyper/internal/apptest"
	"hyper/internal/httpapi"
)

func newFeed(t *testing.T, a *apptest.App, c *http.Cookie) string {
	t.Helper()
	res := a.Do(t, "POST", "/api/feed", struct{}{}, c)
	f := decode[httpapi.Feed](t, res)
	path, ok := strings.CutPrefix(f.URL, apptest.PublicURL+"/feed/")
	if !ok {
		t.Fatalf("feed URL %q", f.URL)
	}
	return "/feed/" + path
}

func ics(t *testing.T, a *apptest.App, path string) string {
	t.Helper()
	res := a.Do(t, "GET", path, nil, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("GET %s: status %d: %s", path, res.Code, res.Body)
	}
	if ct := res.Header().Get("Content-Type"); ct != "text/calendar; charset=utf-8" {
		t.Fatalf("content type %q", ct)
	}
	return res.Body.String()
}

func events(body string) []string {
	var out []string
	for _, ev := range strings.Split(body, "BEGIN:VEVENT\r\n")[1:] {
		var uid, start, summary string
		for _, line := range strings.Split(ev, "\r\n") {
			if v, ok := strings.CutPrefix(line, "UID:"); ok {
				uid = v
			}
			if v, ok := strings.CutPrefix(line, "DTSTART;VALUE=DATE:"); ok {
				start = v
			}
			if v, ok := strings.CutPrefix(line, "SUMMARY:"); ok {
				summary = v
			}
		}
		out = append(out, uid+" "+start+" "+summary)
	}
	return out
}

func assertEvents(t *testing.T, body string, want ...string) {
	t.Helper()
	if got := events(body); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("events:\n got %q\nwant %q", got, want)
	}
}

func TestFeedHasDayPrecisionReleasesWithStableUIDs(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	trackAll(t, a, c, dune, abroad, vague, old)
	path := newFeed(t, a, c)

	body := ics(t, a, path)
	assertEvents(t, body,
		`fake:movie/4:US:theatrical@hyper 20260529 Old (theatrical\, US)`,
		`fake:movie/1:US:theatrical@hyper 20260612 Dune: Part Three (theatrical\, US)`,
		`fake:movie/2:JP:theatrical@hyper 20260620 Abroad (theatrical\, JP)`,
	)
	if !strings.Contains(body, "DTEND;VALUE=DATE:20260613\r\n") || !strings.Contains(body, "DTSTAMP:20260601T120000Z\r\n") {
		t.Fatalf("feed:\n%s", body)
	}

	assertEvents(t, ics(t, a, path+"?type=game"))
	assertEvents(t, ics(t, a, path+"?type=movie"),
		`fake:movie/4:US:theatrical@hyper 20260529 Old (theatrical\, US)`,
		`fake:movie/1:US:theatrical@hyper 20260612 Dune: Part Three (theatrical\, US)`,
		`fake:movie/2:JP:theatrical@hyper 20260620 Abroad (theatrical\, JP)`,
	)
	if res := a.Do(t, "GET", path+"?type=book", nil, nil); res.Code != http.StatusBadRequest {
		t.Fatalf("bad type: status %d", res.Code)
	}
}

func TestFeedLeavesOutShallowDateWithoutReleases(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	noReleases := undated
	noReleases.Date, noReleases.Precision = "2027-05-01", "day"
	trackAll(t, a, c, noReleases)

	assertEvents(t, ics(t, a, newFeed(t, a, c)))
}

func TestFeedGameUIDsCarryPlatformAndRegion(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	trackAll(t, a, c, hollow)
	if res := a.Do(t, "PATCH", "/api/me", map[string]string{"region": "DE"}, c); res.Code != http.StatusOK {
		t.Fatalf("region: status %d", res.Code)
	}

	assertEvents(t, ics(t, a, newFeed(t, a, c)),
		`fake:1234:Nintendo Switch:japan@hyper 20250901 Hollow Game (Nintendo Switch\, japan)`,
		`fake:1234:PC:europe@hyper 20251114 Hollow Game (PC\, europe)`,
	)
}

func TestRegeneratingFeedRevokesOldURL(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	revoked := newFeed(t, a, c)
	fresh := newFeed(t, a, c)

	if res := a.Do(t, "GET", revoked, nil, nil); res.Code != http.StatusNotFound {
		t.Fatalf("old feed: status %d", res.Code)
	}
	ics(t, a, fresh)
	if res := a.Do(t, "GET", "/feed/nope", nil, nil); res.Code != http.StatusNotFound {
		t.Fatalf("unknown feed: status %d", res.Code)
	}
}

func TestFeedOfDisabledUserIsGone(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	path := newFeed(t, a, c)
	if _, err := a.DB.Exec(`UPDATE users SET disabled = 1`); err != nil {
		t.Fatal(err)
	}
	if res := a.Do(t, "GET", path, nil, nil); res.Code != http.StatusNotFound {
		t.Fatalf("status %d", res.Code)
	}
}

func TestMeSaysWhetherAFeedExists(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	if me := decode[httpapi.Me](t, a.Do(t, "GET", "/api/me", nil, c)); me.HasFeed {
		t.Fatal("hasFeed before any Feed URL was created")
	}
	newFeed(t, a, c)
	if me := decode[httpapi.Me](t, a.Do(t, "GET", "/api/me", nil, c)); !me.HasFeed {
		t.Fatal("hasFeed false after creating a Feed URL")
	}
}

func TestItemCalendarDownload(t *testing.T) {
	a := apptest.New(t)
	a.Provider.Add(dune)
	c := a.LoginAdmin(t)
	id := search(t, a, c, "dune")[0].ID

	res := a.Do(t, "GET", fmt.Sprintf("/api/items/%d/calendar.ics", id), nil, c)
	if res.Code != http.StatusOK || res.Header().Get("Content-Type") != "text/calendar; charset=utf-8" ||
		res.Header().Get("Content-Disposition") != `attachment; filename="item-`+fmt.Sprint(id)+`.ics"` {
		t.Fatalf("status %d, headers %v", res.Code, res.Header())
	}
	assertEvents(t, res.Body.String(), `fake:movie/1:US:theatrical@hyper 20260612 Dune: Part Three (theatrical\, US)`)
	if res := a.Do(t, "GET", "/api/items/4242/calendar.ics", nil, c); res.Code != http.StatusNotFound {
		t.Fatalf("unknown item: status %d", res.Code)
	}
}
