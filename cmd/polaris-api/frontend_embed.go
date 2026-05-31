package main

import (
	"embed"
	"io/fs"
	"polarisdata/pkg/frontend"
)

//go:embed all:frontend_dist
var embeddedDistFS embed.FS

func init() {
	sub, err := fs.Sub(embeddedDistFS, "frontend_dist")
	if err == nil {
		frontend.UseEmbeddedFS(sub)
	}
}