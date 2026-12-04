// Package web serves the built frontend, embedded into the binary.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// dist is filled by `bun run build` in frontend/ (see build.sh).
// "all:" keeps the .gitkeep placeholder so the package compiles before a build.
//
//go:embed all:dist
var distFS embed.FS

// Handler serves the embedded files. Unknown paths without a file extension
// fall back to index.html so client-side routing keeps working.
func Handler() http.Handler {
	dist, _ := fs.Sub(distFS, "dist")
	files := http.FileServerFS(dist)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}

		if _, err := fs.Stat(dist, name); err == nil {
			files.ServeHTTP(w, r)
			return
		}
		if path.Ext(name) != "" { // a missing asset is a real 404
			http.NotFound(w, r)
			return
		}
		if _, err := fs.Stat(dist, "index.html"); err != nil {
			http.Error(w, "frontend not built: run ./build.sh", http.StatusServiceUnavailable)
			return
		}
		r.URL.Path = "/" // serve index.html
		files.ServeHTTP(w, r)
	})
}
