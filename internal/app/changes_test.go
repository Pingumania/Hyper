package app_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"testing"
	"time"

	"hyper/internal/apptest"
	"hyper/internal/auth"
	"hyper/internal/httpapi"
	"hyper/internal/provider"
)

// duneThree is upcoming at apptest.Start (2026-06-01): its US theatrical Release is within 90 days.
var duneThree = provider.Item{
	ProviderID: "movie/1", MediaType: provider.Movie, Name: "Dune Three", OriginalName: "Dune Three", OriginalLang: "en", Precision: provider.Day,
	Releases: []provider.Release{
		{Country: "US", ReleaseType: provider.Theatrical, Date: "2026-07-10", Precision: provider.Day},
		{Country: "DE", ReleaseType: provider.Theatrical, Date: "2026-08-01", Precision: provider.Day},
	},
}

func trackOne(t *testing.T, a *apptest.App, c *http.Cookie, it provider.Item) int64 {
	t.Helper()
	a.Provider.Add(it)
	id := search(t, a, c, url.QueryEscape(it.Name))[0].ID
	if res := a.Do(t, "PUT", fmt.Sprintf("/api/library/%d", id), struct{}{}, c); res.Code != http.StatusNoContent {
		t.Fatalf("track: status %d: %s", res.Code, res.Body)
	}
	return id
}

func runWorker(t *testing.T, a *apptest.App) {
	t.Helper()
	if err := a.Worker.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func releaseOf(t *testing.T, d httpapi.ItemDetail, country, typ string) httpapi.Release {
	t.Helper()
	for _, r := range d.Releases {
		if r.Country == country && r.ReleaseType == typ {
			return r
		}
	}
	t.Fatalf("no %s %s Release in %+v", country, typ, d.Releases)
	return httpapi.Release{}
}

// delayDune moves the US date, drops DE and adds a US digital Release.
func delayDune() provider.Item {
	it := duneThree
	it.Releases = []provider.Release{
		{Country: "US", ReleaseType: provider.Theatrical, Date: "2026-07-24", Precision: provider.Day},
		{Country: "US", ReleaseType: provider.Digital, Date: "2026-09-01", Precision: provider.Month},
	}
	return it
}

func TestSyncRecordsDateChanges(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	id := trackOne(t, a, c, duneThree)
	a.Provider.Add(delayDune())

	a.Clock.Advance(24 * time.Hour)
	runWorker(t, a)
	if n := a.Provider.Fetches("movie/1"); n != 2 {
		t.Fatalf("fetches = %d, want 2", n)
	}

	d := decode[httpapi.ItemDetail](t, a.Do(t, "GET", fmt.Sprintf("/api/items/%d", id), nil, c))
	if len(d.Releases) != 2 {
		t.Fatalf("releases %+v", d.Releases)
	}
	us := releaseOf(t, d, "US", "theatrical")
	want := httpapi.DateChange{OldDate: "2026-07-10", OldPrecision: "day", NewDate: "2026-07-24", NewPrecision: "day", ChangedAt: a.Clock.Now().Unix()}
	if us.Date != "2026-07-24" || len(us.History) != 1 || us.History[0] != want {
		t.Fatalf("US theatrical %+v", us)
	}
	if digital := releaseOf(t, d, "US", "digital"); len(digital.History) != 0 {
		t.Fatalf("first appearance recorded as a change: %+v", digital)
	}
}

func changes(t *testing.T, a *apptest.App, c *http.Cookie) []httpapi.ChangeGroup {
	t.Helper()
	return decode[[]httpapi.ChangeGroup](t, a.Do(t, "GET", "/api/changes", nil, c))
}

func TestChanges(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	id := trackOne(t, a, c, duneThree)
	a.Provider.Add(delayDune())
	a.Clock.Advance(24 * time.Hour)
	runWorker(t, a)
	again := delayDune()
	again.Releases[0].Date = "2026-08-07"
	a.Provider.Add(again)
	a.Clock.Advance(24 * time.Hour)
	runWorker(t, a)

	// Region US: only US changes, newest day first.
	got := changes(t, a, c)
	if len(got) != 2 || got[0].Day != "2026-06-03" || got[1].Day != "2026-06-02" || got[0].ItemID != id || got[0].Name != "Dune Three" {
		t.Fatalf("groups %+v", got)
	}
	want := httpapi.Change{Country: "US", ReleaseType: "theatrical", DateChange: httpapi.DateChange{
		OldDate: "2026-07-10", OldPrecision: "day", NewDate: "2026-07-24", NewPrecision: "day", ChangedAt: apptest.Start.Add(24 * time.Hour).Unix()}}
	if len(got[1].Changes) != 1 || got[1].Changes[0] != want {
		t.Fatalf("day 1 %+v", got[1].Changes)
	}

	// Region DE has no Release left: the dropped DE Release and the fallback, the earliest Release (US theatrical), show.
	a.Do(t, "PATCH", "/api/me", map[string]string{"region": "DE"}, c)
	got = changes(t, a, c)
	dropped := httpapi.Change{Country: "DE", ReleaseType: "theatrical", DateChange: httpapi.DateChange{
		OldDate: "2026-08-01", OldPrecision: "day", ChangedAt: apptest.Start.Add(24 * time.Hour).Unix()}}
	if len(got) != 2 || len(got[1].Changes) != 2 || (got[1].Changes[0] != dropped && got[1].Changes[1] != dropped) {
		t.Fatalf("DE groups %+v", got)
	}

	a.CreateLocalUser(t, "bob", "bob-password", "user")
	if got := changes(t, a, a.Login(t, "bob", "bob-password")); len(got) != 0 {
		t.Fatalf("bob sees %+v", got)
	}

	a.Clock.Advance(29*24*time.Hour + time.Hour)
	if got := changes(t, a, a.Login(t, "admin", "admin-password")); len(got) != 1 || got[0].Day != "2026-06-03" {
		t.Fatalf("after 30 days %+v", got)
	}
}

func changeKeys(groups []httpapi.ChangeGroup) []string {
	out := []string{}
	for _, g := range groups {
		for _, c := range g.Changes {
			out = append(out, c.Country+c.Platform+" "+c.Region+c.ReleaseType)
		}
	}
	slices.Sort(out)
	return out
}

func TestChangesWithoutRegionReleaseShowOnlyTheFallback(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	trackOne(t, a, c, abroad)
	a.Do(t, "PATCH", "/api/me", map[string]string{"region": "DE"}, c)
	moved := abroad
	moved.Releases = []provider.Release{
		{Country: "FR", ReleaseType: provider.Theatrical, Date: "2026-06-27", Precision: provider.Day},
		{Country: "JP", ReleaseType: provider.Theatrical, Date: "2026-06-21", Precision: provider.Day},
	}
	a.Provider.Add(moved)
	a.Do(t, "POST", fmt.Sprintf("/api/items/%d/refresh", search(t, a, c, "Abroad")[0].ID), struct{}{}, c)

	if got := changeKeys(changes(t, a, c)); fmt.Sprint(got) != "[JP theatrical]" {
		t.Fatalf("changes %q", got)
	}
}

func TestGameChangesShowOnlyThePickedRelease(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	id := trackOne(t, a, c, hollow)
	moved := hollow
	moved.Releases = slices.Clone(hollow.Releases)
	moved.Releases[0].Date = "2025-11-21" // PC europe
	moved.Releases[2].Date = "2025-11-08" // PC north_america
	a.Provider.Add(moved)
	a.Do(t, "POST", fmt.Sprintf("/api/items/%d/refresh", id), struct{}{}, c)

	for region, want := range map[string]string{"DE": "[PC europe]", "US": "[PC north_america]", "ZA": "[]"} {
		a.Do(t, "PATCH", "/api/me", map[string]string{"region": region}, c)
		if got := changeKeys(changes(t, a, c)); fmt.Sprint(got) != want {
			t.Errorf("%s: changes %q, want %s", region, got, want)
		}
	}
}

func TestSyncTiers(t *testing.T) {
	later := provider.Item{ProviderID: "movie/2", MediaType: provider.Movie, Name: "Later", OriginalName: "Later", Precision: provider.Day,
		Releases: []provider.Release{{Country: "US", ReleaseType: provider.Theatrical, Date: "2026-07-01", Precision: provider.Month}}}
	reissue := matrix
	reissue.ProviderID = "movie/604"
	reissue.Releases = append(slices.Clone(matrix.Releases), provider.Release{Country: "JP", ReleaseType: provider.Physical, Date: "2027-03-01", Precision: provider.Day})
	port := provider.Item{ProviderID: "7", MediaType: provider.Game, Name: "Port", OriginalName: "Port", Precision: provider.Day,
		Releases: []provider.Release{
			{Platform: "PC", Region: "worldwide", Date: "2025-02-01", Precision: provider.Day},
			{Platform: "Switch", Region: "worldwide", Date: "2027-07-01", Precision: provider.Quarter},
		}}
	for _, tc := range []struct {
		name     string
		it       provider.Item
		notYet   time.Duration
		interval time.Duration
	}{
		{"upcoming within 90 days is daily", duneThree, 23 * time.Hour, 24 * time.Hour},
		{"imprecise date is weekly", later, 6 * 24 * time.Hour, 7 * 24 * time.Hour},
		{"Released movie is monthly", matrix, 29 * 24 * time.Hour, 30 * 24 * time.Hour},
		{"Released movie with a later Release is weekly", reissue, 6 * 24 * time.Hour, 7 * 24 * time.Hour},
		{"Released game with an imprecise port is weekly", port, 6 * 24 * time.Hour, 7 * 24 * time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := apptest.New(t)
			c := a.LoginAdmin(t)
			trackOne(t, a, c, tc.it)
			runWorker(t, a)
			a.Clock.Advance(tc.notYet)
			runWorker(t, a)
			if n := a.Provider.Fetches(tc.it.ProviderID); n != 1 {
				t.Fatalf("synced before due: fetches = %d", n)
			}
			a.Clock.Set(apptest.Start.Add(tc.interval))
			runWorker(t, a)
			if n := a.Provider.Fetches(tc.it.ProviderID); n != 2 {
				t.Fatalf("not synced when due: fetches = %d", n)
			}
		})
	}
}

func TestWorkerSyncsDueItemsInParallel(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	for i := range 4 {
		it := duneThree
		it.ProviderID, it.Name = fmt.Sprintf("movie/%d", 10+i), fmt.Sprintf("Parallel %d", i)
		trackOne(t, a, c, it)
	}
	a.Provider.SetFetchDelay(50 * time.Millisecond)
	a.Clock.Advance(24 * time.Hour)
	runWorker(t, a)
	if n := a.Provider.MaxConcurrentFetches(); n < 2 {
		t.Fatalf("max concurrent fetches = %d, want a pool", n)
	}
}

func TestSyncSkipsUntrackedItems(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	id := trackOne(t, a, c, duneThree)
	a.Do(t, "DELETE", fmt.Sprintf("/api/library/%d", id), struct{}{}, c)
	a.Clock.Advance(48 * time.Hour)
	runWorker(t, a)
	if n := a.Provider.Fetches("movie/1"); n != 1 {
		t.Fatalf("fetches = %d, want 1", n)
	}
}

func TestSyncIntervalsComeFromSettings(t *testing.T) {
	a := apptest.New(t)
	a.Env["HYPER_SYNC_DAILY_INTERVAL"] = "1h"
	c := a.LoginAdmin(t)
	trackOne(t, a, c, duneThree)
	a.Clock.Advance(time.Hour)
	runWorker(t, a)
	if n := a.Provider.Fetches("movie/1"); n != 2 {
		t.Fatalf("fetches = %d, want 2", n)
	}
}

func TestAdminRefresh(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	id := trackOne(t, a, c, duneThree)
	a.Provider.Add(delayDune())
	path := fmt.Sprintf("/api/items/%d/refresh", id)

	a.CreateLocalUser(t, "bob", "bob-password", "user")
	if res := a.Do(t, "POST", path, struct{}{}, a.Login(t, "bob", "bob-password")); res.Code != http.StatusForbidden {
		t.Fatalf("user refresh: status %d", res.Code)
	}
	if res := a.Do(t, "POST", path, struct{}{}, c); res.Code != http.StatusNoContent {
		t.Fatalf("refresh: status %d: %s", res.Code, res.Body)
	}
	d := decode[httpapi.ItemDetail](t, a.Do(t, "GET", fmt.Sprintf("/api/items/%d", id), nil, c))
	if us := releaseOf(t, d, "US", "theatrical"); us.Date != "2026-07-24" || len(us.History) != 1 {
		t.Fatalf("US theatrical %+v", us)
	}
	if res := a.Do(t, "POST", "/api/items/42/refresh", struct{}{}, c); res.Code != http.StatusNotFound {
		t.Fatalf("unknown item: status %d", res.Code)
	}
}

func TestWorkerDeletesExpiredSessions(t *testing.T) {
	a := apptest.New(t)
	a.LoginAdmin(t)
	a.Clock.Advance(auth.SessionTTL)
	a.Login(t, "admin", "admin-password")
	runWorker(t, a)
	var n int
	if err := a.DB.QueryRow("SELECT count(*) FROM sessions").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("sessions = %d, want only the live one", n)
	}
}
