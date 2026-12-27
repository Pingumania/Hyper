// Package images proxies provider images through Hyper and caches them on disk under the data directory.
package images

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"log/slog"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/buckket/go-blurhash"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
	"golang.org/x/sync/singleflight"

	"hyper/internal/db"
	"hyper/internal/httperr"
	"hyper/internal/provider"
)

// MaxBytes caps one image fetched from a provider.
const MaxBytes = 20 << 20

type Cache struct {
	DB *sql.DB
	// Dir holds the image files, one subdirectory per Item.
	Dir   string
	HTTP  *http.Client
	Now   func() time.Time
	group singleflight.Group
}

// path is the image's location relative to Dir and under /images/; it changes whenever the source URL does.
func path(itemID int64, src string) string {
	sum := sha256.Sum256([]byte(src))
	return fmt.Sprintf("%d/%s", itemID, hex.EncodeToString(sum[:8]))
}

// Ref returns the image route URL and BlurHash for an Item's source image URL; the BlurHash is empty until the image is first fetched.
func (c *Cache) Ref(ctx context.Context, itemID int64, src string) (url, hash string) {
	if src == "" {
		return "", ""
	}
	p := path(itemID, src)
	// shortcut: one query per image reference, batch it if list pages get slow.
	hash, err := db.New(c.DB).GetImageBlurhash(ctx, p)
	if err != nil && !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, context.Canceled) {
		slog.Error("image blurhash", "path", p, "err", err)
	}
	return "/images/" + p, hash
}

// ServeHTTP serves GET /images/{item}/{key}, and its blurred version under /blur, from the cache, fetching on first request; only image URLs the Item itself stores are ever fetched.
func (c *Cache) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	itemID, err := strconv.ParseInt(r.PathValue("item"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	q := db.New(c.DB)
	p := r.PathValue("item") + "/" + r.PathValue("key")
	src, err := source(r.Context(), q, itemID, p)
	if err != nil {
		httperr.Internal(w, r, err)
		return
	}
	if src == "" {
		http.NotFound(w, r)
		return
	}
	data, err := c.load(r.Context(), q, p)
	if err != nil {
		httperr.Internal(w, r, err)
		return
	}
	if data == nil {
		// A card requests a cover and its blur at once; they share one download, which outlives either request.
		v, err, _ := c.group.Do(p, func() (any, error) {
			return c.fetch(context.WithoutCancel(r.Context()), q, itemID, src, p)
		})
		if err != nil {
			httperr.Log(r, fmt.Errorf("fetch image of item %d: %w", itemID, err))
			http.Error(w, "image unavailable", http.StatusBadGateway)
			return
		}
		data = v.([]byte)
	}
	if strings.HasSuffix(r.URL.Path, "/blur") {
		if data, err = blurred(r.Context(), q, p, data); err != nil {
			httperr.Internal(w, r, err)
			return
		}
	}
	w.Header().Set("Content-Type", http.DetectContentType(data))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.Write(data)
}

// blurred returns the cached image's blurred version, creating it from data for an image cached without one.
func blurred(ctx context.Context, q *db.Queries, p string, data []byte) ([]byte, error) {
	b, err := q.GetImageBlur(ctx, p)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("get blur of image %s: %w", p, err)
	}
	if len(b) > 0 {
		return b, nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode image %s: %w", p, err)
	}
	if b, err = blur(img); err != nil {
		return nil, fmt.Errorf("blur image %s: %w", p, err)
	}
	if err := q.SetImageBlur(ctx, db.SetImageBlurParams{Blur: b, Path: p}); err != nil {
		return nil, fmt.Errorf("store blur of image %s: %w", p, err)
	}
	return b, nil
}

// source returns the image URL of the Item's cover or details whose path is p, or "" when the Item has none.
func source(ctx context.Context, q *db.Queries, itemID int64, p string) (string, error) {
	row, err := q.GetItemImageSources(ctx, itemID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get image sources of item %d: %w", itemID, err)
	}
	var d provider.Details
	if err := json.Unmarshal([]byte(row.Details), &d); err != nil {
		return "", fmt.Errorf("decode details: %w", err)
	}
	srcs := append([]string{row.Cover}, append(d.Screenshots, d.Artwork...)...)
	for _, v := range d.Videos {
		srcs = append(srcs, v.Thumbnail)
	}
	for _, c := range d.Cast {
		srcs = append(srcs, c.Image)
	}
	for _, src := range srcs {
		if src != "" && path(itemID, src) == p {
			return src, nil
		}
	}
	return "", nil
}

// load returns the cached file and marks it used, or nil when it is not cached.
func (c *Cache) load(ctx context.Context, q *db.Queries, p string) ([]byte, error) {
	n, err := q.TouchImage(ctx, db.TouchImageParams{LastUsedAt: c.Now().Unix(), Path: p})
	if err != nil {
		return nil, fmt.Errorf("touch image %s: %w", p, err)
	}
	if n == 0 {
		return nil, nil
	}
	data, err := os.ReadFile(filepath.Join(c.Dir, p))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

// Preload fetches an Item's cover into the cache unless it is there already.
func (c *Cache) Preload(ctx context.Context, itemID int64) error {
	q := db.New(c.DB)
	row, err := q.GetItemImageSources(ctx, itemID)
	if errors.Is(err, sql.ErrNoRows) || err == nil && row.Cover == "" {
		return nil
	}
	if err != nil {
		return fmt.Errorf("get image sources of item %d: %w", itemID, err)
	}
	p := path(itemID, row.Cover)
	data, err := c.load(ctx, q, p)
	if err != nil || data != nil {
		return err
	}
	if _, err := c.fetch(ctx, q, itemID, row.Cover, p); err != nil {
		return fmt.Errorf("fetch image of item %d: %w", itemID, err)
	}
	return nil
}

func (c *Cache) fetch(ctx context.Context, q *db.Queries, itemID int64, src, p string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
	if err != nil {
		return nil, err
	}
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxBytes {
		return nil, errors.New("image too large")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	hash, err := blurhash.Encode(4, 3, thumb(img))
	if err != nil {
		return nil, fmt.Errorf("blurhash: %w", err)
	}
	soft, err := blur(img)
	if err != nil {
		return nil, fmt.Errorf("blur: %w", err)
	}
	file := filepath.Join(c.Dir, p)
	if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), ".tmp-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp.Name(), file); err != nil {
		return nil, err
	}
	err = q.UpsertImage(ctx, db.UpsertImageParams{Path: p, ItemID: itemID, Url: src, Blurhash: hash, Blur: soft, Bytes: int64(len(data)), LastUsedAt: c.Now().Unix()})
	return data, err
}

// Evict deletes unpinned images, least recently used first, until the cache holds at most capBytes.
func (c *Cache) Evict(ctx context.Context, capBytes int64) error {
	q := db.New(c.DB)
	total, err := q.TotalImageBytes(ctx)
	if err != nil || total <= capBytes {
		return err
	}
	rows, err := q.ListUnpinnedImages(ctx)
	if err != nil {
		return fmt.Errorf("list unpinned images: %w", err)
	}
	for _, row := range rows {
		if total <= capBytes {
			break
		}
		if err := c.remove(ctx, q, row.Path); err != nil {
			return err
		}
		total -= row.Bytes
	}
	return nil
}

// Clear deletes every cached image; each is fetched again when a user next sees it.
func (c *Cache) Clear(ctx context.Context) error {
	q := db.New(c.DB)
	paths, err := q.ListImagePaths(ctx)
	if err != nil {
		return fmt.Errorf("list images: %w", err)
	}
	return c.removeAll(ctx, q, paths)
}

// DeleteItem deletes every cached image of an Item; call it before purging the Item.
func (c *Cache) DeleteItem(ctx context.Context, itemID int64) error {
	q := db.New(c.DB)
	paths, err := q.ListItemImagePaths(ctx, itemID)
	if err != nil {
		return fmt.Errorf("list item images: %w", err)
	}
	return c.removeAll(ctx, q, paths)
}

func (c *Cache) removeAll(ctx context.Context, q *db.Queries, paths []string) error {
	for _, p := range paths {
		if err := c.remove(ctx, q, p); err != nil {
			return err
		}
	}
	return nil
}

func (c *Cache) remove(ctx context.Context, q *db.Queries, p string) error {
	if err := q.DeleteImage(ctx, p); err != nil {
		return fmt.Errorf("delete image %s: %w", p, err)
	}
	if err := os.Remove(filepath.Join(c.Dir, p)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("delete image file: %w", err)
	}
	return nil
}

// gaussian blurs while it scales down; its standard deviation is 2.2 px of the result, the look of a 14 px CSS blur on a 200 px wide cover.
var gaussian = draw.Kernel{Support: 6.6, At: func(t float64) float64 { return math.Exp(-t * t / (2 * 2.2 * 2.2)) }}

// blur returns a 32 px wide blurred JPEG of img.
func blur(img image.Image) ([]byte, error) {
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, 32, min(max(32*b.Dy()/b.Dx(), 1), 128)))
	gaussian.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	var buf bytes.Buffer
	err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 90})
	return buf.Bytes(), err
}

// thumbImage samples every step-th pixel, since BlurHash cost grows with the pixel count and needs only a coarse image.
type thumbImage struct {
	image.Image
	step int
}

func thumb(img image.Image) image.Image {
	return thumbImage{img, max(1, img.Bounds().Dx()/32, img.Bounds().Dy()/32)}
}

func (t thumbImage) Bounds() image.Rectangle {
	b := t.Image.Bounds()
	return image.Rect(0, 0, max(1, b.Dx()/t.step), max(1, b.Dy()/t.step))
}

func (t thumbImage) At(x, y int) color.Color {
	b := t.Image.Bounds()
	return t.Image.At(b.Min.X+x*t.step, b.Min.Y+y*t.step)
}
