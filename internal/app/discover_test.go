package app_test

import (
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
	"hyper/internal/provider"
)

var (
	discoverA = dated("movie/71", "Alpha Film", provider.Movie, "2026-09-01", provider.Day)
	discoverB = dated("movie/72", "Beta Film", provider.Movie, "2026-10-01", provider.Day)
)

func discover(t *testing.T, a *apptest.App, c *http.Cookie, query string) []httpapi.ItemSummary {
	t.Helper()
	return decode[[]httpapi.ItemSummary](t, a.Do(t, "GET", "/api/discover?"+query, nil, c))
}

func discoverNames(t *testing.T, a *apptest.App, c *http.Cookie, query string) string {
	t.Helper()
	var s string
	for _, it := range discover(t, a, c, query) {
		s += it.Name + ";"
	}
	return s
}

func TestDiscoverListsAreRefreshedByTheWorkerEverySixHours(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	a.Provider.Add(discoverA, discoverB)
	a.Provider.SetList("popular", provider.Movie, "movie/72", "movie/71")
	a.Provider.SetList("upcoming", provider.Movie, "movie/71")

	if got := discoverNames(t, a, c, "list=popular&type=movie"); got != "" {
		t.Fatalf("before the worker: %q", got)
	}
	runWorker(t, a)
	if got := discoverNames(t, a, c, "list=popular&type=movie"); got != "Beta Film;Alpha Film;" {
		t.Fatalf("popular: %q", got)
	}
	if got := discoverNames(t, a, c, "list=upcoming&type=movie"); got != "Alpha Film;" {
		t.Fatalf("upcoming: %q", got)
	}
	if got := discoverNames(t, a, c, "list=trending&type=movie"); got != "" {
		t.Fatalf("trending: %q", got)
	}
	got := discover(t, a, c, "list=popular&type=movie")[1]
	if got.PrimaryReleaseDate != "2026-09-01" || got.MediaType != provider.Movie || got.Tracked {
		t.Fatalf("entry %+v", got)
	}
	if n := a.Provider.Fetches("movie/71"); n != 0 {
		t.Fatalf("entries fetched in full %d times, want shallow", n)
	}

	a.Provider.SetList("popular", provider.Movie, "movie/71")
	a.Clock.Advance(6*time.Hour - time.Minute)
	runWorker(t, a)
	if got := discoverNames(t, a, c, "list=popular&type=movie"); got != "Beta Film;Alpha Film;" {
		t.Fatalf("refreshed before 6 hours: %q", got)
	}
	a.Clock.Advance(time.Minute)
	runWorker(t, a)
	if got := discoverNames(t, a, c, "list=popular&type=movie"); got != "Alpha Film;" {
		t.Fatalf("after 6 hours: %q", got)
	}
}

func TestDiscoverUpcomingLeavesOutWhatIsAlreadyOut(t *testing.T) {
	a := apptest.New(t) // today is 2026-06-01
	c := a.LoginAdmin(t)
	a.Provider.Add(discoverA,
		dated("movie/73", "Old Film", provider.Movie, "2006-10-19", provider.Day),
		dated("movie/74", "Out Today", provider.Movie, "2026-06-01", provider.Day),
		dated("movie/75", "Tomorrow", provider.Movie, "2026-06-02", provider.Day),
		dated("movie/76", "This Year", provider.Movie, "2026-01-01", provider.Year),
		dated("movie/77", "Someday", provider.Movie, "", provider.TBA),
	)
	ids := []string{"movie/73", "movie/71", "movie/74", "movie/75", "movie/76", "movie/77"}
	a.Provider.SetList("upcoming", provider.Movie, ids...)
	a.Provider.SetList("popular", provider.Movie, ids...)
	runWorker(t, a)

	if got := discoverNames(t, a, c, "list=upcoming&type=movie"); got != "Alpha Film;Tomorrow;This Year;Someday;" {
		t.Fatalf("upcoming: %q", got)
	}
	if got := discoverNames(t, a, c, "list=popular&type=movie"); got != "Old Film;Alpha Film;Out Today;Tomorrow;This Year;Someday;" {
		t.Fatalf("popular: %q", got)
	}
}

func TestDiscoverKeepsTheLastListWhenTheProviderFails(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	a.Provider.Add(discoverA)
	a.Provider.SetList("trending", provider.Movie, "movie/71")
	runWorker(t, a)

	a.Provider.SetErr(errors.New("tmdb: 503 Service Unavailable"))
	a.Clock.Advance(7 * time.Hour)
	runWorker(t, a)
	if got := discoverNames(t, a, c, "list=trending&type=movie"); got != "Alpha Film;" {
		t.Fatalf("trending: %q", got)
	}
}

func TestDiscoverShowsNamesInEveryLanguageInUse(t *testing.T) {
	a := apptest.New(t)
	anna := german(t, a)
	a.Provider.Add(discoverA)
	a.Provider.Translate("movie/71", "de", provider.Item{Name: "Alpha-Film"})
	a.Provider.SetList("popular", provider.Movie, "movie/71")
	runWorker(t, a)
	if got := discoverNames(t, a, anna, "list=popular&type=movie"); got != "Alpha-Film;" {
		t.Fatalf("de: %q", got)
	}
	if got := discoverNames(t, a, a.LoginAdmin(t), "list=popular&type=movie"); got != "Alpha Film;" {
		t.Fatalf("en: %q", got)
	}
}

func TestDiscoverNeedsAListAndAMediaType(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	for _, q := range []string{"", "list=popular", "type=movie", "list=new&type=movie", "list=popular&type=book"} {
		if res := a.Do(t, "GET", "/api/discover?"+q, nil, c); res.Code != http.StatusBadRequest {
			t.Errorf("%q: status %d", q, res.Code)
		}
	}
}

func TestUntrackedItemsArePurgedAfter90DaysWithoutAView(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	o := newOrigin(t, 8)
	tracked := trackOne(t, a, c, duneThree)
	a.Provider.Add(withCover(discoverA, o.URL+"/alpha.png"), discoverB)
	viewed := search(t, a, c, "alpha")[0].ID
	listed := search(t, a, c, "beta")[0].ID
	cover := detail(t, a, c, viewed).Cover
	if res := get(t, a, c, cover); res.Code != http.StatusOK {
		t.Fatalf("image: status %d", res.Code)
	}
	file := filepath.Join(a.DataDir, cover[1:])

	a.Clock.Advance(60 * 24 * time.Hour)
	c = a.LoginAdmin(t)
	detail(t, a, c, viewed)
	a.Clock.Advance(30*24*time.Hour + time.Minute)
	c = a.LoginAdmin(t)
	runWorker(t, a)
	a.Provider.Remove("movie/72")
	if got := searchNames(t, a, c, "q=beta"); got != "[]" {
		t.Fatalf("listed 90 days ago, still found: %s", got)
	}
	if res := a.Do(t, "GET", fmt.Sprintf("/api/items/%d", listed), nil, c); res.Code != http.StatusNotFound {
		t.Fatalf("listed 90 days ago: status %d", res.Code)
	}
	if res := a.Do(t, "GET", fmt.Sprintf("/api/items/%d", viewed), nil, c); res.Code != http.StatusOK {
		t.Fatalf("viewed 30 days ago: status %d", res.Code)
	}

	a.Clock.Advance(90*24*time.Hour + time.Minute)
	c = a.LoginAdmin(t)
	runWorker(t, a)
	a.Provider.Remove("movie/71")
	if res := a.Do(t, "GET", fmt.Sprintf("/api/items/%d", viewed), nil, c); res.Code != http.StatusNotFound {
		t.Fatalf("viewed 90 days ago: status %d", res.Code)
	}
	if _, err := os.Stat(file); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("image file after purge: %v", err)
	}
	if res := a.Do(t, "GET", fmt.Sprintf("/api/items/%d", tracked), nil, c); res.Code != http.StatusOK {
		t.Fatalf("tracked Item: status %d", res.Code)
	}
}

func TestUntrackedItemOpenedWhenStaleIsRefreshedInTheBackground(t *testing.T) {
	a := apptest.New(t)
	c := a.LoginAdmin(t)
	a.Provider.Add(discoverA)
	id := search(t, a, c, "alpha")[0].ID
	detail(t, a, c, id)
	runWorker(t, a)
	if n := a.Provider.Fetches("movie/71"); n != 1 {
		t.Fatalf("untracked Item synced in the background: %d fetches", n)
	}

	renamed := discoverA
	renamed.Name = "Alpha Film Redux"
	a.Provider.Add(renamed)
	a.Clock.Advance(24 * time.Hour)
	detail(t, a, c, id)
	runWorker(t, a)
	if n := a.Provider.Fetches("movie/71"); n != 1 {
		t.Fatalf("refreshed at 24 hours: %d fetches", n)
	}

	a.Clock.Advance(time.Minute)
	if d := detail(t, a, c, id); d.Name != "Alpha Film" || a.Provider.Fetches("movie/71") != 1 {
		t.Fatalf("open waited for a provider call: %q", d.Name)
	}
	runWorker(t, a)
	if d := detail(t, a, c, id); d.Name != "Alpha Film Redux" {
		t.Fatalf("after the worker: %q", d.Name)
	}
	runWorker(t, a)
	if n := a.Provider.Fetches("movie/71"); n != 2 {
		t.Fatalf("refreshed again without a stale open: %d fetches", n)
	}
}
