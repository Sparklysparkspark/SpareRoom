package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestHandler(t *testing.T) {
	site := fstest.MapFS{
		"index.html":          {Data: []byte("home")},
		"backups.html":        {Data: []byte("backups")},
		"_app/immutable/a.js": {Data: []byte("js")},
	}
	h := Handler(site)

	cases := []struct {
		path string
		code int
		body string
	}{
		{"/", 200, "home"},
		{"/backups", 200, "backups"},
		{"/_app/immutable/a.js", 200, "js"},
		{"/healthz", 200, "ok\n"},
		{"/nope", 404, ""},
		{"/_app", 404, ""},
		{"/../index", 3, ""}, // any redirect to the cleaned path (Go versions differ); never escapes the site
	}

	for _, c := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, c.path, nil))
		if rec.Code != c.code && rec.Code/100 != c.code {
			t.Errorf("%s: got status %d, want %d", c.path, rec.Code, c.code)
		}
		if c.body != "" && rec.Body.String() != c.body {
			t.Errorf("%s: got body %q, want %q", c.path, rec.Body.String(), c.body)
		}
	}
}

func TestTrailingSlashRedirect(t *testing.T) {
	h := Handler(fstest.MapFS{"backups.html": {Data: []byte("backups")}})

	for path, want := range map[string]string{
		"/backups/": "/backups",
		"/a/b/":     "/a/b",
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if got := rec.Header().Get("Location"); got != want {
			t.Errorf("%s: redirected to %q, want %q", path, got, want)
		}
	}
}
