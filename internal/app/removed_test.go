package app_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"hyper/internal/apptest"
	"hyper/internal/httpapi"
)

func detail(t *testing.T, a *apptest.App, c *http.Cookie, id int64) httpapi.ItemDetail {
	t.Helper()
	return decode[httpapi.ItemDetail](t, a.Do(t, "GET", fmt.Sprintf("/api/items/%d", id), nil, c))
}

// syncDays advances the clock one day at a time and runs the worker each day.
func syncDays(t *testing.T, a *apptest.App, days int) {
	t.Helper()
	for range days {
		a.Clock.Advance(24 * time.Hour)
		runWorker(t, a)
	}
}

func TestItemIsRemovedAfterThree404sOverThreeDays(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	id := trackOne(t, a, c, duneThree)
	a.Provider.Remove("movie/1")

	syncDays(t, a, 3)
	if d := detail(t, a, c, id); d.RemovedAt != 0 {
		t.Fatalf("removed after 3 syncs over 2 days: %+v", d)
	}
	syncDays(t, a, 1)
	if d := detail(t, a, c, id); d.RemovedAt != a.Clock.Now().Unix() {
		t.Fatalf("removedAt = %d, want %d", d.RemovedAt, a.Clock.Now().Unix())
	}

	fetches := a.Provider.Fetches("movie/1")
	syncDays(t, a, 3)
	if n := a.Provider.Fetches("movie/1"); n != fetches {
		t.Fatalf("Removed Item synced again: %d fetches, want %d", n, fetches)
	}
}

// removeDune tracks duneThree for c, then makes the provider drop it until it is Removed.
func removeDune(t *testing.T, a *apptest.App, c *http.Cookie) int64 {
	t.Helper()
	id := trackOne(t, a, c, duneThree)
	a.Provider.Remove("movie/1")
	syncDays(t, a, 4)
	if d := detail(t, a, c, id); d.RemovedAt == 0 {
		t.Fatal("not Removed")
	}
	return id
}

func TestRemovedItemLeavesCalendarAndFeedAndShowsInChanges(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	a.CreateLocalUser(t, "bob", "bob-password", "user")
	a.CreateLocalUser(t, "eve", "eve-password", "user")
	bob, eve := a.Login(t, "bob", "bob-password"), a.Login(t, "eve", "eve-password")
	id := trackOne(t, a, c, duneThree)
	a.Do(t, "PUT", fmt.Sprintf("/api/library/%d", id), struct{}{}, bob)
	feed := newFeed(t, a, c)
	if got := decode[[]httpapi.CalendarEntry](t, a.Do(t, "GET", "/api/calendar/month?month=2026-07", nil, c)); len(got) == 0 {
		t.Fatal("tracked Item missing from calendar before removal")
	}
	if events(ics(t, a, feed)) == nil {
		t.Fatal("tracked Item missing from Feed before removal")
	}

	a.Provider.Remove("movie/1")
	syncDays(t, a, 4)
	assertEntries(t, decode[[]httpapi.CalendarEntry](t, a.Do(t, "GET", "/api/calendar/month?month=2026-07", nil, c)))
	ag := decode[httpapi.Agenda](t, a.Do(t, "GET", "/api/calendar/agenda", nil, bob))
	assertEntries(t, append(ag.Entries, ag.Later...))
	assertEvents(t, ics(t, a, feed))

	want := httpapi.ChangeGroup{ItemID: id, MediaType: "movie", Name: "Dune Three", Day: "2026-06-05", Removed: true, Changes: []httpapi.Change{}}
	for _, u := range []*http.Cookie{c, bob} {
		got := changes(t, a, u)
		if len(got) != 1 || fmt.Sprint(got[0]) != fmt.Sprint(want) {
			t.Fatalf("changes %+v, want %+v", got, want)
		}
	}
	if got := changes(t, a, eve); len(got) != 0 {
		t.Fatalf("eve does not track it: %+v", got)
	}
}

func TestProviderErrorsNeverCountTowardsRemoved(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	id := trackOne(t, a, c, duneThree)
	a.Provider.Remove("movie/1")

	syncDays(t, a, 1)
	a.Provider.SetErr(context.DeadlineExceeded)
	syncDays(t, a, 3)
	a.Provider.SetErr(errors.New("tmdb: 503 Service Unavailable"))
	syncDays(t, a, 3)
	a.Provider.SetErr(nil)
	syncDays(t, a, 1)
	if d := detail(t, a, c, id); d.RemovedAt != 0 {
		t.Fatalf("timeouts and 5xx counted as 404s: %+v", d)
	}
	syncDays(t, a, 1)
	if d := detail(t, a, c, id); d.RemovedAt == 0 {
		t.Fatal("not Removed after the 3rd 404 over 8 days")
	}
}

func TestMonthlyItemIsCheckedDailyAfterA404(t *testing.T) {
	a := apptest.New(t)
	id := trackOne(t, a, a.LoginAdmin(t), matrix)
	a.Provider.Remove(matrix.ProviderID)

	a.Clock.Advance(30 * 24 * time.Hour)
	runWorker(t, a)
	syncDays(t, a, 3)
	if d := detail(t, a, a.Login(t, "admin", "admin-password"), id); d.RemovedAt == 0 {
		t.Fatalf("not Removed 3 days after the first 404: fetches %d", a.Provider.Fetches(matrix.ProviderID))
	}
}

func TestLibraryMarksRemovedItems(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	removeDune(t, a, c)
	trackOne(t, a, c, matrix)

	lib := items(t, a, c, "/api/library").Items
	if len(lib) != 2 || lib[0].Removed || !lib[1].Removed {
		t.Fatalf("library %+v", lib)
	}
}

func TestSuccessfulSyncRestarts404Count(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	id := trackOne(t, a, c, duneThree)

	a.Provider.Remove("movie/1")
	syncDays(t, a, 2)
	a.Provider.Add(duneThree)
	syncDays(t, a, 1)
	a.Provider.Remove("movie/1")
	syncDays(t, a, 3)
	if d := detail(t, a, c, id); d.RemovedAt != 0 {
		t.Fatalf("404s before a successful sync counted: %+v", d)
	}
	syncDays(t, a, 1)
	if d := detail(t, a, c, id); d.RemovedAt == 0 {
		t.Fatal("not Removed")
	}
}

func TestRemovedItemIsPurgedAfterGracePeriod(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	if code, body := patchSettings(t, a, c, map[string]string{"removed_grace_days": "10"}); code != http.StatusOK {
		t.Fatalf("settings: %d %s", code, body)
	}
	id := removeDune(t, a, c)
	col := newCollection(t, a, c, "Sci-fi")
	a.Do(t, "PUT", fmt.Sprintf("%s/items/%d", col, id), struct{}{}, c)

	a.Clock.Advance(10*24*time.Hour - time.Minute)
	runWorker(t, a)
	if res := a.Do(t, "GET", fmt.Sprintf("/api/items/%d", id), nil, c); res.Code != http.StatusOK {
		t.Fatalf("purged before the grace period: status %d", res.Code)
	}

	a.Clock.Advance(time.Minute)
	runWorker(t, a)
	if res := a.Do(t, "GET", fmt.Sprintf("/api/items/%d", id), nil, c); res.Code != http.StatusNotFound {
		t.Fatalf("after the grace period: status %d", res.Code)
	}
	if got := items(t, a, c, "/api/library"); got.Total != 0 {
		t.Fatalf("library %+v", got)
	}
	if got := items(t, a, c, col+"/items"); got.Total != 0 {
		t.Fatalf("collection %+v", got)
	}
	if got := changes(t, a, c); len(got) != 0 {
		t.Fatalf("changes %+v", got)
	}
}

func TestRemovedItemNobodyTracksIsPurgedAtOnce(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	id := removeDune(t, a, c)

	a.Do(t, "DELETE", fmt.Sprintf("/api/library/%d", id), struct{}{}, c)
	runWorker(t, a)
	if res := a.Do(t, "GET", fmt.Sprintf("/api/items/%d", id), nil, c); res.Code != http.StatusNotFound {
		t.Fatalf("status %d", res.Code)
	}
}

func TestPurgedItemLosesItsCachedImages(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	o := newOrigin(t, 8)
	id := trackOne(t, a, c, withCover(duneThree, o.URL+"/dune.png"))
	cover := detail(t, a, c, id).Cover
	if res := get(t, a, c, cover); res.Code != http.StatusOK {
		t.Fatalf("image: status %d", res.Code)
	}
	file := filepath.Join(a.DataDir, cover[1:])
	if _, err := os.Stat(file); err != nil {
		t.Fatal(err)
	}

	a.Provider.Remove("movie/1")
	syncDays(t, a, 4)
	a.Do(t, "DELETE", fmt.Sprintf("/api/library/%d", id), struct{}{}, c)
	runWorker(t, a)
	if res := a.Do(t, "GET", fmt.Sprintf("/api/items/%d", id), nil, c); res.Code != http.StatusNotFound {
		t.Fatalf("not purged: status %d", res.Code)
	}
	if _, err := os.Stat(file); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("image file after purge: %v", err)
	}
}
