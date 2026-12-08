package app_test

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"hyper/internal/apptest"
	"hyper/internal/httpapi"
	"hyper/internal/provider"
)

// origin is an httptest image host that serves a PNG of the given size for any path and counts requests per path.
type origin struct {
	*httptest.Server
	mu   sync.Mutex
	hits map[string]int
}

func newOrigin(t *testing.T, size int) *origin {
	t.Helper()
	// Noise keeps the PNG near 4 bytes per pixel, so tests can size the cache cap.
	rnd := rand.New(rand.NewPCG(1, 2))
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for x := range size {
		for y := range size {
			img.Set(x, y, color.NRGBA{uint8(rnd.Uint32()), uint8(rnd.Uint32()), uint8(rnd.Uint32()), uint8(rnd.Uint32())})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	o := &origin{hits: map[string]int{}}
	o.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		o.mu.Lock()
		o.hits[r.URL.Path]++
		o.mu.Unlock()
		if strings.HasSuffix(r.URL.Path, ".html") {
			w.Write([]byte("<script>alert(1)</script>"))
			return
		}
		w.Write(buf.Bytes())
	}))
	t.Cleanup(o.Close)
	return o
}

func (o *origin) Hits(path string) int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.hits[path]
}

func withCover(it provider.Item, cover string) provider.Item {
	it.Cover = cover
	return it
}

func get(t *testing.T, a *apptest.App, c *http.Cookie, path string) *httptest.ResponseRecorder {
	t.Helper()
	return a.Do(t, "GET", path, nil, c)
}

func TestImageRouteFetchesOnceAndCaches(t *testing.T) {
	a := apptest.New(t)
	o := newOrigin(t, 64)
	a.Provider.Add(withCover(matrix, o.URL+"/matrix.png"))
	c := a.LoginAdmin(t)

	m := search(t, a, c, "matrix")[0]
	if !strings.HasPrefix(m.Cover, "/images/") || m.CoverBlurhash != "" {
		t.Fatalf("cover before first request %q %q", m.Cover, m.CoverBlurhash)
	}
	for range 2 {
		res := get(t, a, c, m.Cover)
		if res.Code != http.StatusOK {
			t.Fatalf("status %d: %s", res.Code, res.Body)
		}
		if ct := res.Header().Get("Content-Type"); ct != "image/png" {
			t.Fatalf("content type %q", ct)
		}
		if cc := res.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") || !strings.Contains(cc, "max-age=31536000") {
			t.Fatalf("cache control %q", cc)
		}
		if _, err := png.Decode(res.Body); err != nil {
			t.Fatal(err)
		}
	}
	if n := o.Hits("/matrix.png"); n != 1 {
		t.Fatalf("origin hit %d times", n)
	}
	got := search(t, a, c, "matrix")[0]
	if got.Cover != m.Cover || len(got.CoverBlurhash) < 6 {
		t.Fatalf("after fetch %q %q", got.Cover, got.CoverBlurhash)
	}
	if d := decode[httpapi.ItemDetail](t, get(t, a, c, fmt.Sprintf("/api/items/%d", m.ID))); d.CoverBlurhash != got.CoverBlurhash {
		t.Fatalf("detail blurhash %q", d.CoverBlurhash)
	}
}

func TestImageRouteServesOnlyKnownCovers(t *testing.T) {
	a := apptest.New(t)
	o := newOrigin(t, 8)
	a.Provider.Add(withCover(matrix, o.URL+"/matrix.png"), withCover(undated, o.URL+"/page.html"))
	c := a.LoginAdmin(t)
	got := search(t, a, c, "matrix")

	if res := get(t, a, nil, got[0].Cover); res.Code != http.StatusUnauthorized {
		t.Fatalf("no session: status %d", res.Code)
	}
	for _, path := range []string{fmt.Sprintf("/images/%d/0000000000000000", got[0].ID), "/images/x/y", fmt.Sprintf("/images/%d/%s", got[1].ID, got[0].Cover[strings.LastIndex(got[0].Cover, "/")+1:])} {
		if res := get(t, a, c, path); res.Code != http.StatusNotFound {
			t.Fatalf("%s: status %d", path, res.Code)
		}
	}
	if res := get(t, a, c, got[1].Cover); res.Code != http.StatusBadGateway {
		t.Fatalf("non-image: status %d", res.Code)
	}
}

func TestWorkerEvictsUnpinnedImagesLeastRecentlyUsed(t *testing.T) {
	a := apptest.New(t)
	o := newOrigin(t, 300)
	c := a.LoginAdmin(t)
	films := make([]provider.Item, 4)
	covers := make([]string, 4)
	for i := range films {
		films[i] = withCover(dated(fmt.Sprintf("movie/%d", i), fmt.Sprintf("Film%d", i), provider.Movie, "2026-01-01", provider.Day), fmt.Sprintf("%s/%d.png", o.URL, i))
		a.Provider.Add(films[i])
		covers[i] = search(t, a, c, films[i].Name)[0].Cover
	}
	track(t, a, c, "/api/library", films[0])
	var size int
	for _, cover := range covers {
		size = get(t, a, c, cover).Body.Len()
		a.Clock.Advance(time.Second)
	}
	get(t, a, c, covers[1])
	if size*2 > 1<<20 || size*3 < 1<<20 {
		t.Fatalf("test image is %d bytes, want 2 but not 3 per MB", size)
	}
	a.Env["HYPER_IMAGE_CACHE_CAP_MB"] = "1"
	if err := a.Worker.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Film0 is tracked and Film1 was used last; Film2 and Film3 are evicted and fetched again.
	for i, want := range []int{1, 1, 2, 2} {
		get(t, a, c, covers[i])
		if n := o.Hits(fmt.Sprintf("/%d.png", i)); n != want {
			t.Errorf("Film%d: origin hit %d times, want %d", i, n, want)
		}
	}
}

func TestDeleteItemImagesRemovesCachedFiles(t *testing.T) {
	a := apptest.New(t)
	o := newOrigin(t, 8)
	a.Provider.Add(withCover(matrix, o.URL+"/matrix.png"))
	c := a.LoginAdmin(t)
	m := search(t, a, c, "matrix")[0]
	get(t, a, c, m.Cover)

	if err := a.Worker.Images.DeleteItem(context.Background(), m.ID); err != nil {
		t.Fatal(err)
	}
	if got := search(t, a, c, "matrix")[0]; got.CoverBlurhash != "" {
		t.Fatalf("blurhash kept %q", got.CoverBlurhash)
	}
	if entries, _ := os.ReadDir(filepath.Join(a.DataDir, "images", fmt.Sprint(m.ID))); len(entries) != 0 {
		t.Fatalf("files kept: %v", entries)
	}
	get(t, a, c, m.Cover)
	if n := o.Hits("/matrix.png"); n != 2 {
		t.Fatalf("origin hit %d times, want 2", n)
	}
}
