package public

import (
	"bytes"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/web"
)

func serveStorageImage(folder, rawFile string) *web.Response {
	filename := filepath.Base(strings.TrimSpace(rawFile))
	if filename == "" || filename == "." || filename == ".." {
		return web.Abort(http.StatusNotFound)
	}

	data, err := os.ReadFile(filepath.Join("storage", "uploads", folder, filename))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	ext := strings.ToLower(filepath.Ext(filename))
	ct := ""
	switch ext {
	case ".svg":
		ct = "image/svg+xml"
	case ".webp":
		ct = "image/webp"
	default:
		ct = mime.TypeByExtension(ext)
	}
	if ct == "" {
		ct = http.DetectContentType(data)
	}

	return web.Stream(func(w io.Writer) error {
		_, writeErr := bytes.NewReader(data).WriteTo(w)
		return writeErr
	}).
		WithHeader("Content-Type", ct).
		WithHeader("Cache-Control", "public, max-age=86400")
}

func BrandMedia(r *web.Request) *web.Response {
	return serveStorageImage("brand", r.PathValue("file"))
}

func GalleryMedia(r *web.Request) *web.Response {
	return serveStorageImage("gallery", r.PathValue("file"))
}

func PaymentMedia(r *web.Request) *web.Response {
	return serveStorageImage("payments", r.PathValue("file"))
}
