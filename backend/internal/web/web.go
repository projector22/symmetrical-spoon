// SPDX-License-Identifier: GPL-3.0-or-later

// Package web serves the compiled single-page frontend. Unknown paths fall
// back to index.html so client-side routing works on reload.
package web

import (
	"embed"
	"errors"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// dist holds the SvelteKit build, copied here by `make build`. The .gitkeep
// file keeps the embed pattern valid before the frontend has been built.
//
//go:embed all:dist
var dist embed.FS

// Embedded returns the embedded frontend build as a filesystem rooted at
// the build output.
func Embedded() fs.FS {
	sub, _ := fs.Sub(dist, "dist") // cannot fail: "dist" is a valid path
	return sub
}

const notBuilt = `<!doctype html><title>Mastermind</title>
<p>The frontend has not been built. Run <code>make build</code>, or use the
Vite dev server (<code>make dev-frontend</code>) during development.</p>`

// Handler serves files from fsys, falling back to index.html for paths that
// do not match a file. Hashed assets under _app/immutable are cached
// forever; everything else must be revalidated so deploys take effect.
func Handler(fsys fs.FS) http.Handler {
	files := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}
		if info, err := fs.Stat(fsys, name); err == nil && !info.IsDir() {
			// Go's built-in MIME table (and distroless images) lack this type.
			if path.Ext(name) == ".webmanifest" {
				w.Header().Set("Content-Type", "application/manifest+json")
			}
			if strings.HasPrefix(name, "_app/immutable/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				w.Header().Set("Cache-Control", "no-cache")
			}
			files.ServeHTTP(w, r)
			return
		}
		serveIndex(w, r, fsys)
	})
}

func serveIndex(w http.ResponseWriter, r *http.Request, fsys fs.FS) {
	index, err := fs.ReadFile(fsys, "index.html")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if errors.Is(err, fs.ErrNotExist) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(notBuilt))
		return
	}
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(index)
}
