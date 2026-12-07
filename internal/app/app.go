// Package app is SpareRoom's HTTP API and background checker.
package app

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Sparklysparkspark/SpareRoom/internal/backrest"
	"github.com/Sparklysparkspark/SpareRoom/internal/htpasswd"
	"github.com/Sparklysparkspark/SpareRoom/internal/store"
)

const (
	sessionCookie = "spareroom_session"
	sessionTTL    = 12 * time.Hour
	csrfHeader    = "X-SpareRoom"
)

// App holds everything the API needs.
type App struct {
	Store       *store.Store
	Logins      *htpasswd.File // rest-server's login file
	Incoming    string         // friends' backups, mounted read only
	BackrestURL string
	RestoreDir  string   // where test restores land, as a path inside the Backrest container
	ExtraHosts  []string // other names this panel is opened by, e.g. behind a reverse proxy
	Now         func() time.Time

	mu       sync.Mutex
	sessions map[string]time.Time
	failures map[string][]time.Time // recent failed sign-ins per client IP
}

func (a *App) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

// backrest returns a client using the saved Backrest login.
func (a *App) backrest() *backrest.Client {
	st := a.Store.Get()
	return &backrest.Client{URL: a.BackrestURL, Username: st.BackrestUser, Password: st.BackrestPassword}
}

// Register adds the API routes to mux.
func (a *App) Register(mux *http.ServeMux) {
	open := func(pattern string, h http.HandlerFunc) { mux.Handle(pattern, a.guard(h, false)) }
	auth := func(pattern string, h http.HandlerFunc) { mux.Handle(pattern, a.guard(h, true)) }

	open("GET /api/session", a.session)
	open("POST /api/login", a.login)
	open("POST /api/logout", a.logout)

	auth("GET /api/overview", a.overview)
	auth("GET /api/settings", a.getSettings)
	auth("POST /api/settings", a.saveSettings)
	auth("POST /api/alerts/test", a.testAlert)
	auth("GET /api/folders", a.folders)

	auth("POST /api/backups/{plan}/run", a.runBackup)
	auth("POST /api/backups/{plan}/test", a.testRestore)

	auth("POST /api/hosted", a.addHosted)
	auth("POST /api/hosted/{name}/reset", a.resetHosted)
	auth("POST /api/hosted/{name}/remove", a.removeHosted)

	auth("POST /api/join/check", a.checkJoin)
	auth("POST /api/join", a.join)

	auth("POST /api/safety/kit", a.kit)
	auth("POST /api/safety/split", a.split)
	auth("POST /api/safety/hold", a.hold)
	auth("POST /api/safety/held/{id}/release", a.release)
	auth("POST /api/safety/held/{id}/cancel", a.cancelRelease)
	auth("POST /api/safety/held/{id}/remove", a.removeHeld)
	auth("POST /api/safety/combine", a.combine)

	mux.Handle("/api/", a.guard(func(w http.ResponseWriter, r *http.Request) {
		fail(w, http.StatusNotFound, "no such API call")
	}, false))
}

// guard sets API headers, blocks cross-site requests, and optionally
// requires a signed-in session.
func (a *App) guard(h http.HandlerFunc, needSession bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// DNS rebinding: a website can point its own name at this NAS and then
		// talk to it as "itself". Only answer to names a home network uses.
		if !a.allowedHost(r.Host) {
			fail(w, http.StatusMisdirectedRequest, "open SpareRoom by the NAS's IP address or local name")
			return
		}
		// Browsers can't add a custom header to a cross-site request without
		// our permission, so this stops other websites from posting here.
		if r.Method != http.MethodGet && r.Header.Get(csrfHeader) != "1" {
			fail(w, http.StatusForbidden, "missing "+csrfHeader+" header")
			return
		}
		if needSession && !a.validSession(r) {
			fail(w, http.StatusUnauthorized, "please sign in")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		h(w, r)
	})
}

// allowedHost accepts IP addresses, single-word names (truenas), home-network
// suffixes, and any names listed in ExtraHosts.
func (a *App) allowedHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.ToLower(strings.TrimSuffix(strings.Trim(host, "[]"), "."))
	if net.ParseIP(host) != nil || !strings.Contains(host, ".") || slices.Contains(a.ExtraHosts, host) {
		return true
	}
	for _, suffix := range []string{".local", ".lan", ".home", ".internal", ".home.arpa", ".ts.net"} {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}
	return false
}

func (a *App) validSession(r *http.Request) bool {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	exp, ok := a.sessions[c.Value]
	if !ok || a.now().After(exp) {
		delete(a.sessions, c.Value)
		return false
	}
	return true
}

func (a *App) session(w http.ResponseWriter, r *http.Request) {
	st := a.Store.Get()
	reply(w, map[string]any{
		"signedIn":  a.validSession(r),
		"name":      st.Name,
		"setupDone": st.Name != "" && st.BackrestUser != "",
	})
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Username, Password string }
	if !read(w, r, &in) {
		return
	}
	ip := clientIP(r)
	if a.tooManyFailures(ip) {
		fail(w, http.StatusTooManyRequests, "Too many wrong tries. Wait a minute and try again.")
		return
	}

	c := &backrest.Client{URL: a.BackrestURL, Username: in.Username, Password: in.Password}
	cfg, err := c.GetConfig(r.Context())
	switch {
	case errors.Is(err, backrest.ErrUnauthorized):
		a.recordFailure(ip)
		fail(w, http.StatusUnauthorized, "That isn't your Backrest username and password.")
		return
	case err != nil:
		fail(w, http.StatusBadGateway, "SpareRoom can't reach Backrest. Is the app running? ("+err.Error()+")")
		return
	case !cfg.AuthEnabled():
		// With no Backrest login, anyone on the network could use Backrest, and
		// anything typed here would "work". Refuse until a login exists.
		if cfg.HasUsers() {
			// Backrest's first-run page can leave this ticked.
			fail(w, http.StatusConflict, "Backrest's login is switched off, so anyone on your network can open it. In Backrest, go to Settings > Authentication, untick \"Disable authentication\", then sign in here.")
			return
		}
		fail(w, http.StatusConflict, "Backrest doesn't have a login yet. Open Backrest, create one, then sign in here with it.")
		return
	}

	if err := a.Store.Update(func(st *store.State) error {
		st.BackrestUser, st.BackrestPassword = in.Username, in.Password
		return nil
	}); err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}

	token := randomToken(32)
	a.mu.Lock()
	if a.sessions == nil {
		a.sessions = map[string]time.Time{}
	}
	a.sessions[token] = a.now().Add(sessionTTL)
	a.mu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteStrictMode, MaxAge: int(sessionTTL.Seconds()),
	})
	reply(w, map[string]bool{"ok": true})
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		a.mu.Lock()
		delete(a.sessions, c.Value)
		a.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Path: "/", MaxAge: -1})
	reply(w, map[string]bool{"ok": true})
}

// checkPassword re-confirms the Backrest password before showing secrets.
func (a *App) checkPassword(pw string) bool {
	stored := a.Store.Get().BackrestPassword
	return stored != "" && subtle.ConstantTimeCompare([]byte(pw), []byte(stored)) == 1
}

func (a *App) tooManyFailures(ip string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	cutoff := a.now().Add(-time.Minute)
	var recent []time.Time
	for _, t := range a.failures[ip] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	if a.failures == nil {
		a.failures = map[string][]time.Time{}
	}
	a.failures[ip] = recent
	return len(recent) >= 5
}

func (a *App) recordFailure(ip string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.failures == nil {
		a.failures = map[string][]time.Time{}
	}
	a.failures[ip] = append(a.failures[ip], a.now())
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func randomToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func read(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		fail(w, http.StatusBadRequest, "couldn't read the request")
		return false
	}
	return true
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// Run starts the background checker and blocks until ctx ends.
func (a *App) Run(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		if err := a.checkAndAlert(ctx); err != nil {
			log.Printf("checker: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func trimLower(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
