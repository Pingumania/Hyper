package app_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"hyper/internal/apptest"
	"hyper/internal/httpapi"
	"hyper/internal/provider"
)

// dune is upcoming at apptest.Start (2026-06-01): its US theatrical Release is within 90 days.
var dune = provider.Item{
	ProviderID: "movie/1", MediaType: provider.Movie, Name: "Dune Three", OriginalName: "Dune Three", OriginalLang: "en", Precision: provider.Day,
	Releases: []provider.Release{
		{Country: "US", ReleaseType: provider.Theatrical, Date: "2026-07-10", Precision: provider.Day},
		{Country: "DE", ReleaseType: provider.Theatrical, Date: "2026-08-01", Precision: provider.Day},
	},
}

func track(t *testing.T, a *apptest.App, c *http.Cookie, it provider.Item) int64 {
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
	it := dune
	it.Releases = []provider.Release{
		{Country: "US", ReleaseType: provider.Theatrical, Date: "2026-07-24", Precision: provider.Day},
		{Country: "US", ReleaseType: provider.Digital, Date: "2026-09-01", Precision: provider.Month},
	}
	return it
}

func TestSyncRecordsDateChanges(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	id := track(t, a, c, dune)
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
