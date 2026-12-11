package admin

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"sorak/models"
)

func removeOldBrandLogos(keep string) {
	dir := filepath.Join("storage", "uploads", "brand")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() && e.Name() != keep {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

type BrandLogoUploadForm struct {
	File *web.Upload `json:"file"`
}

func UploadBrandLogo(r *web.Request) *web.Response {
	r.SetLimits(web.Limits{Body: 10 << 20, Uploads: 10 << 20, Fields: 50, Files: 5})
	form, err := r.Bind[BrandLogoUploadForm]()
	if err != nil || form.File == nil {
		return web.Invalid("file", "File logo gagal dibaca atau belum dipilih. Maksimal 5 MB.")
	}
	file, err := form.File.Open()
	if err != nil {
		return web.Invalid("file", "Gagal membuka file logo yang diunggah.")
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(form.File.Name))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp", ".svg":
	default:
		return web.Invalid("file", "Format logo harus PNG, JPG, WEBP, atau SVG.")
	}

	uploadDir := filepath.Join("storage", "uploads", "brand")
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return web.Fail(err)
	}

	var rnd [4]byte
	_, _ = rand.Read(rnd[:])
	filename := fmt.Sprintf("logo-%d-%s%s", time.Now().Unix(), hex.EncodeToString(rnd[:]), ext)
	destPath := filepath.Join(uploadDir, filename)

	dst, err := os.Create(destPath)
	if err != nil {
		return web.Fail(err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, io.LimitReader(file, 5<<20)); err != nil {
		return web.Fail(err)
	}

	ctx := r.Context()
	cur, err := db.Table("company_settings").First[models.CompanySetting](ctx)
	if err != nil {
		return web.Fail(err)
	}

	logoURL := "/api/public/media/brand/" + filename
	if _, err := db.Table("company_settings").Where("id", "=", cur.ID).Update(ctx, db.Values{
		"logo_url":   logoURL,
		"updated_at": time.Now(),
	}); err != nil {
		return web.Fail(err)
	}

	removeOldBrandLogos(filename)
	updated, _ := db.Table("company_settings").Where("id", "=", cur.ID).First[models.CompanySetting](ctx)
	return web.JSON(map[string]any{
		"logo_url": logoURL,
		"settings": updated,
	}).WithStatus(http.StatusCreated)
}

func DeleteBrandLogo(r *web.Request) *web.Response {
	ctx := r.Context()
	cur, err := db.Table("company_settings").First[models.CompanySetting](ctx)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("company_settings").Where("id", "=", cur.ID).Update(ctx, db.Values{
		"logo_url":   "",
		"updated_at": time.Now(),
	}); err != nil {
		return web.Fail(err)
	}
	removeOldBrandLogos("")
	updated, _ := db.Table("company_settings").Where("id", "=", cur.ID).First[models.CompanySetting](ctx)
	return web.JSON(map[string]any{
		"logo_url": "",
		"settings": updated,
	})
}
