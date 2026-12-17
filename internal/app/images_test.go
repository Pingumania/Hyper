package app_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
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

func (o *origin) Total() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	n := 0
	for _, h := range o.hits {
		n += h
	}
	return n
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

func withDetailImages(it provider.Item, o *origin) provider.Item {
	it.Details = provider.Details{
		Cast:        []provider.Credit{{Name: "Keanu Reeves", Image: o.URL + "/face.png"}},
		Videos:      []provider.Video{{Name: "Trailer", URL: "https://www.youtube.com/watch?v=x", Thumbnail: o.URL + "/thumb.png"}},
		Screenshots: []string{o.URL + "/shot.png"},
		Artwork:     []string{o.URL + "/art.png"},
	}
	return it
}

func detailImages(d *httpapi.Details) []httpapi.Image {
	return []httpapi.Image{d.Cast[0].Image, d.Videos[0].Thumbnail, d.Screenshots[0], d.Artwork[0]}
}

func TestDetailImagesGoThroughImageRoute(t *testing.T) {
	a := apptest.New(t)
	o := newOrigin(t, 16)
	a.Provider.Add(withDetailImages(matrix, o))
	c := a.LoginAdmin(t)
	id := search(t, a, c, "matrix")[0].ID

	d := detail(t, a, c, id).Details
	if d == nil || len(d.Cast) != 1 || len(d.Videos) != 1 || len(d.Screenshots) != 1 || len(d.Artwork) != 1 {
		t.Fatalf("details %+v", d)
	}
	if d.Videos[0].URL != "https://www.youtube.com/watch?v=x" {
		t.Fatalf("video link %q", d.Videos[0].URL)
	}
	refs := detailImages(d)
	for i, ref := range refs {
		if !strings.HasPrefix(ref.URL, fmt.Sprintf("/images/%d/", id)) || ref.Blurhash != "" {
			t.Fatalf("image %d before first request %+v", i, ref)
		}
		for range 2 {
			if res := get(t, a, c, ref.URL); res.Code != http.StatusOK {
				t.Fatalf("%s: status %d", ref.URL, res.Code)
			}
		}
	}
	for _, p := range []string{"/thumb.png", "/shot.png", "/art.png"} {
		if n := o.Hits(p); n != 1 {
			t.Fatalf("%s: origin hit %d times", p, n)
		}
	}
	for i, ref := range detailImages(detail(t, a, c, id).Details) {
		if ref.URL != refs[i].URL || len(ref.Blurhash) < 6 {
			t.Fatalf("image %d after fetch %+v", i, ref)
		}
	}
}

func TestDetailImagesOfTrackedItemsAreEvictedAndPurged(t *testing.T) {
	a := apptest.New(t)
	o := newOrigin(t, 300)
	it := withCover(withDetailImages(matrix, o), o.URL+"/cover.png")
	c := a.LoginAdmin(t)
	track(t, a, c, "/api/library", it)
	m := search(t, a, c, "matrix")[0]
	refs := detailImages(detail(t, a, c, m.ID).Details)
	get(t, a, c, m.Cover)
	for _, ref := range refs {
		a.Clock.Advance(time.Second)
		get(t, a, c, ref.URL)
	}

	// Only the cover of a tracked Item is pinned; the 1 MB cap evicts the least recently used detail images, photo, thumbnail and screenshot.
	a.Env["HYPER_IMAGE_CACHE_CAP_MB"] = "1"
	if err := a.Worker.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	get(t, a, c, m.Cover)
	get(t, a, c, refs[2].URL)
	if n, s := o.Hits("/cover.png"), o.Hits("/shot.png"); n != 1 || s != 2 {
		t.Fatalf("cover hit %d times, screenshot %d times", n, s)
	}

	if err := a.Worker.Images.DeleteItem(context.Background(), m.ID); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(filepath.Join(a.DataDir, "images", fmt.Sprint(m.ID))); len(entries) != 0 {
		t.Fatalf("files kept: %v", entries)
	}
}

func TestImageRouteRefusesURLsNotInTheItem(t *testing.T) {
	a := apptest.New(t)
	o := newOrigin(t, 8)
	a.Provider.Add(withDetailImages(matrix, o), withCover(undated, o.URL+"/other.png"))
	c := a.LoginAdmin(t)
	got := search(t, a, c, "matrix")
	other := got[1].Cover
	if d := detail(t, a, c, got[0].ID).Details; d == nil || len(d.Screenshots) != 1 {
		t.Fatalf("details %+v", d)
	}

	// Under the first Item: the second Item's cover key, and the key of an origin URL no Item stores.
	sum := sha256.Sum256([]byte(o.URL + "/evil.png"))
	for _, path := range []string{fmt.Sprintf("/images/%d/%s", got[0].ID, other[strings.LastIndex(other, "/")+1:]), fmt.Sprintf("/images/%d/%s", got[0].ID, hex.EncodeToString(sum[:8]))} {
		if res := get(t, a, c, path); res.Code != http.StatusNotFound {
			t.Fatalf("%s: status %d", path, res.Code)
		}
	}
	if n := o.Total(); n != 0 {
		t.Fatalf("origin hit %d times", n)
	}
}

func TestImageRouteServesWebp(t *testing.T) {
	a := apptest.New(t)
	webp, err := os.ReadFile("testdata/cocv1v.webp")
	if err != nil {
		t.Fatal(err)
	}
	o := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(webp) }))
	t.Cleanup(o.Close)
	a.Provider.Add(withCover(matrix, o.URL+"/cover.webp"))
	c := a.LoginAdmin(t)

	m := search(t, a, c, "matrix")[0]
	res := get(t, a, c, m.Cover)
	if res.Code != http.StatusOK {
		t.Fatalf("status %d: %s", res.Code, res.Body)
	}
	if ct := res.Header().Get("Content-Type"); ct != "image/webp" {
		t.Fatalf("content type %q", ct)
	}
	if !bytes.Equal(res.Body.Bytes(), webp) {
		t.Fatal("body differs from origin")
	}
	if got := search(t, a, c, "matrix")[0]; len(got.CoverBlurhash) < 6 {
		t.Fatalf("blurhash %q", got.CoverBlurhash)
	}
}

func TestWorkerPreloadsDiscoverCovers(t *testing.T) {
	a := apptest.New(t)
	o := newOrigin(t, 8)
	// A cover that cannot be decoded must not stop the others.
	a.Provider.Add(withCover(discoverA, o.URL+"/bad.html"), withCover(discoverB, o.URL+"/b.png"))
	a.Provider.SetList("popular", provider.Movie, "movie/71", "movie/72")
	a.Provider.SetList("trending", provider.Movie, "movie/72")
	c := a.LoginAdmin(t)

	runWorker(t, a)
	if n := o.Hits("/b.png"); n != 1 {
		t.Fatalf("cover fetched %d times by the worker, want 1", n)
	}
	b := discover(t, a, c, "list=popular&type=movie")[1]
	if b.CoverBlurhash == "" {
		t.Fatal("no BlurHash before the first view")
	}
	if res := get(t, a, c, b.Cover); res.Code != http.StatusOK {
		t.Fatalf("status %d", res.Code)
	}
	a.Clock.Advance(7 * time.Hour)
	runWorker(t, a)
	if n := o.Hits("/b.png"); n != 1 {
		t.Fatalf("cached cover fetched again: %d times", n)
	}
}

func TestImageBlurIsStoredWithTheImage(t *testing.T) {
	a := apptest.New(t)
	o := newOrigin(t, 64)
	a.Provider.Add(withCover(matrix, o.URL+"/matrix.png"))
	c := a.LoginAdmin(t)
	cover := search(t, a, c, "matrix")[0].Cover

	var codes [2]int
	var wg sync.WaitGroup
	for i, path := range []string{cover, cover + "/blur"} {
		wg.Go(func() { codes[i] = get(t, a, c, path).Code })
	}
	wg.Wait()
	if codes != [2]int{http.StatusOK, http.StatusOK} {
		t.Fatalf("status %v", codes)
	}
	if n := o.Hits("/matrix.png"); n != 1 {
		t.Fatalf("origin hit %d times", n)
	}
	for _, stored := range []bool{true, false} {
		if !stored {
			// An image cached before blurs existed has none.
			if _, err := a.DB.Exec("UPDATE images SET blur = x''"); err != nil {
				t.Fatal(err)
			}
		}
		res := get(t, a, c, cover+"/blur")
		cfg, format, err := image.DecodeConfig(res.Body)
		if err != nil || format != "jpeg" || cfg.Width != 32 {
			t.Fatalf("stored %v: status %d, %s %+v, %v", stored, res.Code, format, cfg, err)
		}
	}
	if res := get(t, a, nil, cover+"/blur"); res.Code != http.StatusUnauthorized {
		t.Fatalf("no session: status %d", res.Code)
	}
}
