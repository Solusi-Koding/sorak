package webdist

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var raw embed.FS

var Dist, _ = fs.Sub(raw, "dist")
