package app_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"hyper/internal/app"
	"hyper/internal/apptest"
	"hyper/internal/httpapi"
	"hyper/internal/provider"
)

func maintain(t *testing.T, a *apptest.App, c *http.Cookie, action string) httpapi.Maintenance {
	t.Helper()
	return decode[httpapi.Maintenance](t, a.Do(t, "POST", "/api/maintenance/"+action, struct{}{}, c))
}

func TestMaintenanceSyncsTheLibraryBeforeItIsDue(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	trackOne(t, a, c, duneThree)
	runWorker(t, a)
	before := a.Provider.Fetches(duneThree.ProviderID)

	a.Clock.Advance(time.Minute)
	if m := maintain(t, a, c, "sync-library"); m.Tracked != 1 || m.LibraryDue != 1 {
		t.Fatalf("requested: %+v", m)
	}
	runWorker(t, a)
	if n := a.Provider.Fetches(duneThree.ProviderID); n != before+1 {
		t.Fatalf("%d fetches, want %d", n, before+1)
	}
	m := decode[httpapi.Maintenance](t, a.Do(t, "GET", "/api/maintenance", nil, c))
	if m.LibraryDue != 0 || m.SyncedAt != a.Clock.Now().Unix() {
		t.Fatalf("after the worker: %+v", m)
	}
	runWorker(t, a)
	if n := a.Provider.Fetches(duneThree.ProviderID); n != before+1 {
		t.Fatalf("synced again without a request: %d fetches", n)
	}
}

func TestMaintenanceSyncsDiscoverBeforeItIsDue(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	a.Provider.Add(discoverA, discoverB)
	a.Provider.SetList("popular", provider.Movie, "movie/71")
	runWorker(t, a)

	a.Provider.SetList("popular", provider.Movie, "movie/72")
	if m := maintain(t, a, c, "sync-discover"); !m.DiscoverDue {
		t.Fatalf("requested: %+v", m)
	}
	if got := discoverNames(t, a, c, "list=popular&type=movie"); got != "Alpha Film;" {
		t.Fatalf("before the worker: %q", got)
	}
	runWorker(t, a)
	if got := discoverNames(t, a, c, "list=popular&type=movie"); got != "Beta Film;" {
		t.Fatalf("after the worker: %q", got)
	}
	if m := decode[httpapi.Maintenance](t, a.Do(t, "GET", "/api/maintenance", nil, c)); m.DiscoverDue {
		t.Fatalf("after the worker: %+v", m)
	}
}

func TestMaintenanceClearsImagesOfTrackedItemsToo(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	o := newOrigin(t, 8)
	id := trackOne(t, a, c, withCover(duneThree, o.URL+"/dune.png"))
	cover := detail(t, a, c, id).Cover
	get(t, a, c, cover)
	if m := decode[httpapi.Maintenance](t, a.Do(t, "GET", "/api/maintenance", nil, c)); m.ImageBytes == 0 {
		t.Fatalf("before: %+v", m)
	}
	if m := maintain(t, a, c, "clear-images"); m.ImageBytes != 0 {
		t.Fatalf("after: %+v", m)
	}
	if files, _ := os.ReadDir(filepath.Join(a.DataDir, "images", fmt.Sprint(id))); len(files) != 0 {
		t.Fatalf("files kept: %v", files)
	}
	if res := get(t, a, c, cover); res.Code != http.StatusOK || o.Hits("/dune.png") != 2 {
		t.Fatalf("status %d, origin hit %d times, want 2", res.Code, o.Hits("/dune.png"))
	}
}

func TestMaintenanceClearsOnlyLeftovers(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	named := func(id, name string) provider.Item {
		return dated(id, name, provider.Movie, "2026-09-01", provider.Day)
	}
	sequel, listedSequel, opened := named("movie/81", "Tracked Sequel"), named("movie/82", "Listed Sequel"), named("movie/83", "Opened Film")
	parent, listed := duneThree, discoverA
	parent.Related = []provider.Related{{Relation: "sequel", Item: sequel}}
	listed.Related = []provider.Related{{Relation: "sequel", Item: listedSequel}}
	a.Provider.Add(listed, discoverB, opened)
	a.Provider.SetList("popular", provider.Movie, "movie/71")
	tracked := trackOne(t, a, c, parent)
	runWorker(t, a)
	detail(t, a, c, search(t, a, c, "alpha")[0].ID)
	leftover := search(t, a, c, "beta")[0].ID
	openedID := search(t, a, c, "opened")[0].ID

	if m := maintain(t, a, c, "clear-leftovers"); m.Leftovers != 2 || !m.LeftoversDue {
		t.Fatalf("requested: %+v", m)
	}
	detail(t, a, c, openedID)
	runWorker(t, a)
	var names string
	if err := a.DB.QueryRow("SELECT group_concat(original_name, ';') FROM (SELECT original_name FROM items ORDER BY original_name)").Scan(&names); err != nil {
		t.Fatal(err)
	}
	if want := "Alpha Film;" + duneThree.OriginalName + ";Listed Sequel;Opened Film;Tracked Sequel"; names != want {
		t.Fatalf("kept %q, want %q", names, want)
	}
	for id, want := range map[int64]int{tracked: http.StatusOK, leftover: http.StatusNotFound} {
		if res := a.Do(t, "GET", fmt.Sprintf("/api/items/%d", id), nil, c); res.Code != want {
			t.Errorf("item %d: status %d, want %d", id, res.Code, want)
		}
	}
	if m := decode[httpapi.Maintenance](t, a.Do(t, "GET", "/api/maintenance", nil, c)); m.LeftoversDue {
		t.Fatalf("after the worker: %+v", m)
	}
}

func TestMaintenanceIsAdminOnlyAndKnowsItsActions(t *testing.T) {
	a := apptest.New(t)
	admin := a.LoginAdmin(t)
	a.CreateLocalUser(t, "bob", "bob-password", "user")
	bob := a.Login(t, "bob", "bob-password")
	if res := a.Do(t, "GET", "/api/maintenance", nil, bob); res.Code != http.StatusForbidden {
		t.Errorf("user reads: status %d", res.Code)
	}
	if res := a.Do(t, "POST", "/api/maintenance/clear-images", struct{}{}, bob); res.Code != http.StatusForbidden {
		t.Errorf("user clears: status %d", res.Code)
	}
	if res := a.Do(t, "POST", "/api/maintenance/nope", struct{}{}, admin); res.Code != http.StatusNotFound {
		t.Errorf("unknown action: status %d", res.Code)
	}
}

func TestMaintenanceWakesTheWorker(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	trackOne(t, a, c, duneThree)
	runWorker(t, a)
	before := a.Provider.Fetches(duneThree.ProviderID)

	cfg := app.Config{DB: a.DB, Now: a.Clock.Now, Getenv: func(string) string { return "" }, Providers: []provider.Provider{a.Provider}, DataDir: a.DataDir, SPA: apptest.SPA, Wake: make(chan struct{}, 1)}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); app.NewWorker(cfg).Run(ctx) }()
	defer func() { cancel(); <-done }()
	a.Handler = app.New(cfg)
	maintain(t, a, c, "sync-library")
	for deadline := time.Now().Add(10 * time.Second); a.Provider.Fetches(duneThree.ProviderID) == before; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the worker waited for its tick")
		}
	}
}
