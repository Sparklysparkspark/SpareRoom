package app

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Sparklysparkspark/SpareRoom/internal/htpasswd"
	"github.com/Sparklysparkspark/SpareRoom/internal/store"
)

// fakeBackrest implements the few Backrest calls SpareRoom makes.
type fakeBackrest struct {
	mu  sync.Mutex
	cfg map[string]any
}

func newFakeBackrest() *fakeBackrest {
	return &fakeBackrest{cfg: map[string]any{
		"modno":    float64(1), // JSON numbers decode as float64
		"instance": "nas",
		"auth":     map[string]any{"users": []any{map[string]any{"name": "admin", "passwordBcrypt": "********"}}},
	}}
}

func (f *fakeBackrest) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if u, p, ok := r.BasicAuth(); !ok || u != "admin" || p != "backrest-pw" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	var body map[string]any
	json.NewDecoder(r.Body).Decode(&body)

	switch strings.TrimPrefix(r.URL.Path, "/v1.Backrest/") {
	case "GetConfig":
		json.NewEncoder(w).Encode(f.cfg)
	case "SetConfig":
		if body["modno"] != f.cfg["modno"] {
			w.WriteHeader(http.StatusPreconditionFailed)
			json.NewEncoder(w).Encode(map[string]string{"message": "config modno mismatch"})
			return
		}
		body["modno"] = body["modno"].(float64) + 1
		f.cfg = body
		json.NewEncoder(w).Encode(f.cfg)
	case "AddRepo":
		repos, _ := f.cfg["repos"].([]any)
		f.cfg["repos"] = append(repos, body["repo"])
		json.NewEncoder(w).Encode(f.cfg)
	case "GetSummaryDashboard":
		w.Write([]byte(`{}`))
	default:
		http.NotFound(w, r)
	}
}

func (f *fakeBackrest) config() map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	data, _ := json.Marshal(f.cfg)
	var out map[string]any
	json.Unmarshal(data, &out)
	return out
}

type node struct {
	t      *testing.T
	app    *App
	srv    *httptest.Server
	cookie *http.Cookie
	br     *fakeBackrest
}

func newNode(t *testing.T, now *time.Time) *node {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	br := newFakeBackrest()
	brSrv := httptest.NewServer(br)
	t.Cleanup(brSrv.Close)

	a := &App{
		Store: st, Logins: &htpasswd.File{Path: filepath.Join(dir, ".htpasswd")},
		Incoming: t.TempDir(), BackrestURL: brSrv.URL, RestoreDir: "/data/restore-tests",
		Now: func() time.Time { return *now },
	}
	mux := http.NewServeMux()
	a.Register(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return &node{t: t, app: a, srv: srv, br: br}
}

// call sends a request and decodes the reply. want is the expected status.
func (n *node) call(method, path string, in any, want int) map[string]any {
	n.t.Helper()
	var body io.Reader
	if in != nil {
		data, _ := json.Marshal(in)
		body = bytes.NewReader(data)
	}
	req, _ := http.NewRequest(method, n.srv.URL+path, body)
	req.Header.Set("X-SpareRoom", "1")
	if n.cookie != nil {
		req.AddCookie(n.cookie)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		n.t.Fatal(err)
	}
	defer res.Body.Close()
	for _, c := range res.Cookies() {
		if c.Name == sessionCookie {
			n.cookie = c
		}
	}
	var out map[string]any
	json.NewDecoder(res.Body).Decode(&out)
	if res.StatusCode != want {
		n.t.Fatalf("%s %s: status %d, want %d (%v)", method, path, res.StatusCode, want, out)
	}
	return out
}

func (n *node) signIn() {
	n.call("POST", "/api/login", map[string]string{"username": "admin", "password": "backrest-pw"}, 200)
}

func TestGuards(t *testing.T) {
	now := time.Now()
	n := newNode(t, &now)

	n.call("GET", "/api/overview", nil, 401)
	n.call("POST", "/api/login", map[string]string{"username": "admin", "password": "nope"}, 401)

	// No custom header means another website could be posting: refuse.
	res, _ := http.Post(n.srv.URL+"/api/login", "application/json", strings.NewReader(`{}`))
	if res.StatusCode != 403 {
		t.Fatalf("POST without header: %d", res.StatusCode)
	}

	for range 4 { // 5 wrong tries in total, counting the one above
		n.call("POST", "/api/login", map[string]string{"username": "admin", "password": "nope"}, 401)
	}
	n.call("POST", "/api/login", map[string]string{"username": "admin", "password": "backrest-pw"}, 429)
}

func TestAllowedHost(t *testing.T) {
	a := &App{ExtraHosts: []string{"nas.example.com"}}
	for host, want := range map[string]bool{
		"192.168.1.10:30880": true, "[::1]:30880": true, "truenas:30880": true, "truenas.local": true,
		"nas.example.com": true, "evil.example.com": false, "attacker.com:30880": false,
	} {
		if got := a.allowedHost(host); got != want {
			t.Errorf("%s: got %v, want %v", host, got, want)
		}
	}
}

func TestRefusesBackrestWithoutLogin(t *testing.T) {
	now := time.Now()
	n := newNode(t, &now)
	n.br.cfg["auth"] = map[string]any{"disabled": true}
	n.call("POST", "/api/login", map[string]string{"username": "admin", "password": "backrest-pw"}, 409)
}

func TestInviteJoinSplitRecover(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	var alertMu sync.Mutex
	var alertTitles []string
	alertSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		alertMu.Lock()
		alertTitles = append(alertTitles, r.Header.Get("Title"))
		alertMu.Unlock()
	}))
	defer alertSrv.Close()
	// Validate only allows plain http for home-network hosts; httptest uses 127.0.0.1.
	alertURL := strings.Replace(alertSrv.URL, "127.0.0.1", "localhost", 1)

	judah, sam := newNode(t, &now), newNode(t, &now)
	judah.signIn()
	sam.signIn()
	judah.call("POST", "/api/settings", map[string]string{"name": "Judah", "tailscaleAddr": "100.64.0.1", "alertUrl": alertURL}, 200)
	sam.call("POST", "/api/settings", map[string]string{"name": "sam", "tailscaleAddr": "100.64.0.2", "alertUrl": alertURL}, 200)

	// Judah offers Sam 500 GB.
	inv := judah.call("POST", "/api/hosted", map[string]any{"name": "sam", "quotaGB": 500}, 200)
	if inv["dataset"] != "spareroom/incoming/sam" {
		t.Fatalf("dataset = %v", inv["dataset"])
	}
	if ok, _ := judah.app.Logins.Has("sam"); !ok {
		t.Fatal("sam's rest-server login wasn't written")
	}
	judah.call("POST", "/api/hosted", map[string]any{"name": "sam", "quotaGB": 1}, 409)

	// Sam pastes the invite.
	code := inv["invite"].(string)
	check := sam.call("POST", "/api/join/check", map[string]string{"code": code}, 200)
	if check["host"] != "judah" || check["needsPassword"] != true {
		t.Fatalf("check = %v", check)
	}
	sam.call("POST", "/api/join", map[string]any{"code": code, "folders": []string{"/userdata/../etc"}, "password": "a long enough password"}, 400)
	sam.call("POST", "/api/join", map[string]any{"code": code, "folders": []string{"/userdata/photos"}, "password": "short"}, 400)
	sam.call("POST", "/api/join", map[string]any{"code": code, "folders": []string{"/userdata/photos"}, "password": "a long enough password"}, 200)

	cfg := sam.br.config()
	repo := cfg["repos"].([]any)[0].(map[string]any)
	if repo["id"] != "spareroom-judah" || repo["uri"] != "rest:http://100.64.0.1:8000/sam/main" || repo["password"] != "a long enough password" {
		t.Fatalf("repo = %v", repo)
	}
	plan := cfg["plans"].([]any)[0].(map[string]any)
	if plan["repo"] != "spareroom-judah" || len(plan["hooks"].([]any)) != 1 {
		t.Fatalf("plan = %v", plan)
	}

	// Changing the alert link updates SpareRoom's hooks in Backrest, and only those.
	sam.br.mu.Lock()
	sam.br.cfg["plans"].([]any)[0].(map[string]any)["hooks"] = append(
		sam.br.cfg["plans"].([]any)[0].(map[string]any)["hooks"].([]any),
		map[string]any{"actionCommand": map[string]any{"command": "echo mine"}})
	sam.br.mu.Unlock()
	sam.call("POST", "/api/settings", map[string]string{"name": "sam", "tailscaleAddr": "100.64.0.2", "alertUrl": "https://ntfy.sh/sam-new"}, 200)
	hooks := sam.br.config()["plans"].([]any)[0].(map[string]any)["hooks"].([]any)
	if len(hooks) != 2 || !strings.Contains(mustJSON(hooks), "ntfy.sh/sam-new") || !strings.Contains(mustJSON(hooks), "echo mine") {
		t.Fatalf("hooks after alert change = %s", mustJSON(hooks))
	}
	sam.call("POST", "/api/settings", map[string]string{"name": "sam", "tailscaleAddr": "100.64.0.2", "alertUrl": alertURL}, 200)

	// Recovery kit needs the password again.
	sam.call("POST", "/api/safety/kit", map[string]string{"password": "wrong"}, 401)
	kit := sam.call("POST", "/api/safety/kit", map[string]string{"password": "backrest-pw"}, 200)
	if kit["backupPassword"] != "a long enough password" || !strings.Contains(mustJSON(kit["destinations"]), "100.64.0.1") {
		t.Fatalf("kit = %v", kit)
	}

	// Sam splits the password among three friends.
	sam.call("POST", "/api/safety/split", map[string]any{"password": "backrest-pw", "holders": []string{"judah", "judah", "alex"}}, 400)
	split := sam.call("POST", "/api/safety/split", map[string]any{"password": "backrest-pw", "holders": []string{"judah", "alex", "jordan"}}, 200)
	pieces := split["pieces"].([]any)
	codeFor := func(i int) string { return pieces[i].(map[string]any)["code"].(string) }

	// Judah holds piece 0. Releasing it alerts Sam and waits 72 hours.
	judah.call("POST", "/api/safety/hold", map[string]string{"code": codeFor(0)}, 200)
	held := judah.call("GET", "/api/overview", nil, 200)["held"].([]any)[0].(map[string]any)
	id := held["id"].(string)
	judah.call("POST", "/api/safety/held/"+id+"/release", nil, 200)
	alertMu.Lock()
	gotAlert := strings.Join(alertTitles, "|")
	alertMu.Unlock()
	if !strings.Contains(gotAlert, "Password recovery started") {
		t.Fatalf("owner wasn't alerted; alerts: %q", gotAlert)
	}
	held = judah.call("GET", "/api/overview", nil, 200)["held"].([]any)[0].(map[string]any)
	if held["ready"] == true || held["code"] != nil {
		t.Fatalf("piece released before the wait: %v", held)
	}

	now = now.Add(73 * time.Hour)
	judah.call("GET", "/api/overview", nil, 401) // sessions last 12 hours
	judah.signIn()
	sam.signIn()
	held = judah.call("GET", "/api/overview", nil, 200)["held"].([]any)[0].(map[string]any)
	if held["ready"] != true || held["code"] != codeFor(0) {
		t.Fatalf("piece not released after the wait: %v", held)
	}

	// Any two pieces rebuild the password; one isn't enough.
	sam.call("POST", "/api/safety/combine", map[string]any{"codes": []string{codeFor(0)}}, 400)
	got := sam.call("POST", "/api/safety/combine", map[string]any{"codes": []string{codeFor(2), codeFor(0)}}, 200)
	if got["password"] != "a long enough password" {
		t.Fatalf("combined = %v", got)
	}

	// A piece from a different split doesn't silently replace the held one.
	split2 := sam.call("POST", "/api/safety/split", map[string]any{"password": "backrest-pw", "holders": []string{"judah", "alex", "jordan"}}, 200)
	newCode := split2["pieces"].([]any)[0].(map[string]any)["code"].(string)
	judah.call("POST", "/api/safety/hold", map[string]string{"code": codeFor(0)}, 200) // same piece again: fine
	judah.call("POST", "/api/safety/hold", map[string]any{"code": newCode}, 409)
	judah.call("POST", "/api/safety/hold", map[string]any{"code": newCode, "replace": true}, 200)

	// Changing the alert link makes existing pieces stale (they'd warn the old link).
	out := sam.call("POST", "/api/settings", map[string]string{"name": "sam", "tailscaleAddr": "100.64.0.2", "alertUrl": "https://ntfy.sh/other"}, 200)
	if out["piecesStale"] != true || sam.app.Store.Get().Split != nil {
		t.Fatalf("pieces not marked stale: %v", out)
	}

	// Removing Sam takes away their login.
	judah.call("POST", "/api/hosted/sam/remove", nil, 200)
	if ok, _ := judah.app.Logins.Has("sam"); ok {
		t.Fatal("sam's login is still there")
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
