// Package web serves the prerendered SpareRoom UI.
package web

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// Handler serves files from site. SvelteKit writes each page as "name.html",
// so a request for "/backups" is answered with "backups.html".
func Handler(site fs.FS) http.Handler {
	files := http.FileServerFS(site)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok\n"))
	})

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w)

		// Pages load assets by relative path, so "/backups/" would look for
		// "/backups/_app/..." and break. Send it to "/backups" instead.
		if p := r.URL.Path; p != "/" && strings.HasSuffix(p, "/") {
			http.Redirect(w, r, path.Clean(p), http.StatusMovedPermanently)
			return
		}

		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" {
			files.ServeHTTP(w, r) // index.html
			return
		}
		if isFile(site, name) {
			files.ServeHTTP(w, r)
			return
		}
		if isFile(site, name+".html") {
			http.ServeFileFS(w, r, site, name+".html")
			return
		}
		http.NotFound(w, r)
	})

	return mux
}

func isFile(site fs.FS, name string) bool {
	info, err := fs.Stat(site, name)
	return err == nil && !info.IsDir()
}

func setSecurityHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
}
