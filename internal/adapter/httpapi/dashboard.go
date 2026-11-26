package httpapi

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// dashboard serves the embedded single-page dashboard. Paths that are not
// files fall back to index.html so client-side routes survive a reload.
func (s *Server) dashboard() http.Handler {
	if s.cfg.Dashboard == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			writeText(w, http.StatusNotFound, "the dashboard is not part of this build\n")
		})
	}
	files := http.FileServerFS(s.cfg.Dashboard)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}
		if _, err := fs.Stat(s.cfg.Dashboard, name); err != nil {
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/"
			w.Header().Set("Cache-Control", "no-cache")
			files.ServeHTTP(w, r2)
			return
		}
		if strings.HasPrefix(name, "assets/") {
			// Vite fingerprints asset file names, so they never change.
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})
}
