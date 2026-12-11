package admin

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"sorak/models"
)

func ListGalleryAlbums(r *web.Request) *web.Response {
	ctx := r.Context()
	albums, err := db.Table("gallery_albums").OrderBy("sort_order").OrderByDesc("id").Get[models.GalleryAlbum](ctx)
	if err != nil {
		return web.Fail(err)
	}
	photos, _ := db.Table("gallery_photos").OrderBy("sort_order").OrderBy("id").Get[models.GalleryPhoto](ctx)
	photoMap := make(map[int64][]models.GalleryPhoto)
	for _, p := range photos {
		photoMap[p.AlbumID] = append(photoMap[p.AlbumID], p)
	}
	for i := range albums {
		albums[i].Photos = photoMap[albums[i].ID]
		albums[i].PhotoCount = len(albums[i].Photos)
		if albums[i].CoverURL == "" && len(albums[i].Photos) > 0 {
			albums[i].CoverURL = albums[i].Photos[0].ImageURL
		}
	}
	return web.JSON(map[string]any{"albums": albums})
}

type GalleryAlbumForm struct {
	Title       string `json:"title"`
	EventName   string `json:"event_name"`
	AlbumDate   string `json:"album_date"`
	Description string `json:"description"`
	CoverURL    string `json:"cover_url"`
	IsPublished bool   `json:"is_published"`
	SortOrder   int    `json:"sort_order"`
}

func (f *GalleryAlbumForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(2)),
	)
}

func CreateGalleryAlbum(r *web.Request) *web.Response {
	form, err := r.Validate[GalleryAlbumForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	slug := slugify(form.Title) + "-" + fmt.Sprintf("%d", now.Unix()%10000)
	id, err := db.Table("gallery_albums").InsertGetID(r.Context(), db.Values{
		"title":        strings.TrimSpace(form.Title),
		"slug":         slug,
		"event_name":   strings.TrimSpace(form.EventName),
		"album_date":   strings.TrimSpace(form.AlbumDate),
		"description":  strings.TrimSpace(form.Description),
		"cover_url":    strings.TrimSpace(form.CoverURL),
		"is_published": form.IsPublished,
		"sort_order":   form.SortOrder,
		"created_at":   now,
		"updated_at":   now,
	})
	if err != nil {
		return web.Fail(err)
	}
	a, _ := db.Table("gallery_albums").Where("id", "=", id).First[models.GalleryAlbum](r.Context())
	return web.JSON(map[string]any{"album": a}).WithStatus(http.StatusCreated)
}

func UpdateGalleryAlbum(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	form, err := r.Validate[GalleryAlbumForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("gallery_albums").Where("id", "=", id).Update(r.Context(), db.Values{
		"title":        strings.TrimSpace(form.Title),
		"event_name":   strings.TrimSpace(form.EventName),
		"album_date":   strings.TrimSpace(form.AlbumDate),
		"description":  strings.TrimSpace(form.Description),
		"cover_url":    strings.TrimSpace(form.CoverURL),
		"is_published": form.IsPublished,
		"sort_order":   form.SortOrder,
		"updated_at":   time.Now(),
	}); err != nil {
		return web.Fail(err)
	}
	a, _ := db.Table("gallery_albums").Where("id", "=", id).First[models.GalleryAlbum](r.Context())
	return web.JSON(map[string]any{"album": a})
}

func DeleteGalleryAlbum(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	_, _ = db.Table("gallery_photos").Where("album_id", "=", id).Delete(r.Context())
	_, _ = db.Table("gallery_albums").Where("id", "=", id).Delete(r.Context())
	return web.NoContent()
}

type GalleryPhotoForm struct {
	Title     string `json:"title"`
	Caption   string `json:"caption"`
	ImageURL  string `json:"image_url"`
	SortOrder int    `json:"sort_order"`
}

func AddGalleryPhoto(r *web.Request) *web.Response {
	albumID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	form, err := r.Bind[GalleryPhotoForm]()
	if err != nil || strings.TrimSpace(form.ImageURL) == "" {
		return web.Invalid("image_url", "URL gambar wajib diisi.")
	}
	now := time.Now()
	id, err := db.Table("gallery_photos").InsertGetID(r.Context(), db.Values{
		"album_id":   albumID,
		"title":      strings.TrimSpace(form.Title),
		"caption":    strings.TrimSpace(form.Caption),
		"image_url":  strings.TrimSpace(form.ImageURL),
		"sort_order": form.SortOrder,
		"created_at": now,
		"updated_at": now,
	})
	if err != nil {
		return web.Fail(err)
	}
	p, _ := db.Table("gallery_photos").Where("id", "=", id).First[models.GalleryPhoto](r.Context())
	return web.JSON(map[string]any{"photo": p}).WithStatus(http.StatusCreated)
}

func DeleteGalleryPhoto(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	_, _ = db.Table("gallery_photos").Where("id", "=", id).Delete(r.Context())
	return web.NoContent()
}

type GalleryUploadForm struct {
	File *web.Upload `json:"file"`
}

func UploadGalleryImage(r *web.Request) *web.Response {
	r.SetLimits(web.Limits{Body: 10 << 20, Uploads: 10 << 20, Fields: 20, Files: 2})
	form, err := r.Bind[GalleryUploadForm]()
	if err != nil || form.File == nil {
		return web.Invalid("file", "File foto galeri wajib dipilih.")
	}
	f, err := form.File.Open()
	if err != nil {
		return web.Invalid("file", "Gagal membuka gambar.")
	}
	defer f.Close()

	ext := strings.ToLower(filepath.Ext(form.File.Name))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp":
	default:
		return web.Invalid("file", "Format harus JPG, PNG, atau WEBP.")
	}
	dir := filepath.Join("storage", "uploads", "gallery")
	_ = os.MkdirAll(dir, 0o755)
	var rnd [4]byte
	_, _ = rand.Read(rnd[:])
	fname := fmt.Sprintf("gal-%d-%s%s", time.Now().Unix(), hex.EncodeToString(rnd[:]), ext)
	dst, err := os.Create(filepath.Join(dir, fname))
	if err != nil {
		return web.Fail(err)
	}
	defer dst.Close()
	if _, err := io.Copy(dst, io.LimitReader(f, 5<<20)); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"url": "/api/public/media/gallery/" + fname}).WithStatus(http.StatusCreated)
}
