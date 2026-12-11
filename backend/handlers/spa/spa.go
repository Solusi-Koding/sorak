package spa

import (
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"go.laravel.com/web"

	"sorak/webdist"
)

// Serve serves the Svelte build embedded in webdist.Dist, falling back to index.html for client-side routes.
func Serve(r *web.Request) *web.Response {
	cleanPath := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if cleanPath == "" || cleanPath == "." {
		cleanPath = "index.html"
	}

	if info, err := fs.Stat(webdist.Dist, cleanPath); err == nil && !info.IsDir() {
		return serveFile(cleanPath)
	}

	if cleanPath != "index.html" {
		if ext := path.Ext(cleanPath); ext != "" && !strings.HasPrefix(cleanPath, "api/") {
			return web.Abort(http.StatusNotFound)
		}
	}

	return serveFile("index.html")
}

func serveFile(relPath string) *web.Response {
	f, err := webdist.Dist.Open(relPath)
	if err != nil {
		if relPath == "index.html" {
			return web.HTML("<!doctype html><html lang=\"id\"><body><p>Frontend bundle belum di-build. Jalankan <code>make build</code>.</p></body></html>")
		}
		return web.Abort(http.StatusNotFound)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return web.Abort(http.StatusInternalServerError)
	}

	ext := strings.ToLower(path.Ext(relPath))
	contentType := ""
	switch ext {
	case ".svg":
		contentType = "image/svg+xml"
	case ".webp":
		contentType = "image/webp"
	default:
		contentType = mime.TypeByExtension(ext)
	}
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}

	res := web.Stream(func(w io.Writer) error {
		_, writeErr := w.Write(data)
		return writeErr
	}).WithHeader("Content-Type", contentType)

	if strings.HasPrefix(relPath, "assets/") {
		res = res.WithHeader("Cache-Control", "public, max-age=31536000, immutable")
	} else if relPath == "index.html" {
		res = res.WithHeader("Cache-Control", "no-cache")
	}

	return res
}
