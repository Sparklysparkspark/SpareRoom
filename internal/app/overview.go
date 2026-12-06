package app

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Sparklysparkspark/SpareRoom/internal/alerts"
	"github.com/Sparklysparkspark/SpareRoom/internal/backrest"
	"github.com/Sparklysparkspark/SpareRoom/internal/spare"
	"github.com/Sparklysparkspark/SpareRoom/internal/store"
)

// How long before silence counts as a problem.
const (
	backupOverdue   = 2 * 24 * time.Hour // own backups run daily
	receiveOverdue  = 7 * 24 * time.Hour // friends' backups to us
	testOverdue     = 90 * 24 * time.Hour
	releaseWait     = 72 * time.Hour
	fullWarnPercent = 90
)

// Problem is something the owner should know about, in plain words.
type Problem struct {
	Key    string `json:"key"`   // stable ID, used to avoid repeat alerts
	Level  string `json:"level"` // "bad" or "warn"
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Link   string `json:"link"` // UI page that fixes it
	Alert  bool   `json:"-"`    // worth a phone alert (not just a dashboard note)
}

type BackupView struct {
	Plan       string     `json:"plan"`
	Friend     string     `json:"friend"`
	Paths      []string   `json:"paths"`
	Health     string     `json:"health"` // good, warn, bad
	Status     string     `json:"status"` // one plain sentence
	LastGoodMs int64      `json:"lastGoodMs"`
	LastStatus string     `json:"lastStatus"`
	NextMs     int64      `json:"nextMs"`
	Protected  int64      `json:"protectedBytes"`
	Success30d int64      `json:"success30d"`
	Failed30d  int64      `json:"failed30d"`
	Test       store.Test `json:"test"`
	Managed    bool       `json:"managed"` // created by SpareRoom
}

type HostedView struct {
	Name       string      `json:"name"`
	QuotaBytes int64       `json:"quotaBytes"`
	Usage      spare.Usage `json:"usage"`
	HasLogin   bool        `json:"hasLogin"`
	Health     string      `json:"health"`
	Status     string      `json:"status"`
}

type HeldView struct {
	ID          string     `json:"id"`
	Owner       string     `json:"owner"`
	Received    time.Time  `json:"received"`
	ReleaseFrom *time.Time `json:"releaseFrom,omitempty"`
	Ready       bool       `json:"ready"`
	Code        string     `json:"code,omitempty"` // only once the wait is over
}

type Overview struct {
	Name          string       `json:"name"`
	TailscaleAddr string       `json:"tailscaleAddr"`
	AlertURL      bool         `json:"alertSet"`
	Backrest      string       `json:"backrest"` // "ok" or an error
	Backups       []BackupView `json:"backups"`
	Hosted        []HostedView `json:"hosted"`
	Held          []HeldView   `json:"held"`
	Split         *store.Split `json:"split"`
	HasPassword   bool         `json:"hasPassword"` // a SpareRoom backup password exists in Backrest
	Problems      []Problem    `json:"problems"`
	Folders       string       `json:"foldersRoot"`
}

func (a *App) overview(w http.ResponseWriter, r *http.Request) {
	a.refreshTests(r.Context())
	reply(w, a.buildOverview(r.Context()))
}

func (a *App) buildOverview(ctx context.Context) Overview {
	st := a.Store.Get()
	now := a.now()
	o := Overview{
		Name: st.Name, TailscaleAddr: st.TailscaleAddr, AlertURL: st.AlertURL != "",
		Split: st.Split, Backrest: "ok", Folders: foldersRoot,
	}
	add := func(p Problem) { o.Problems = append(o.Problems, p) }

	// Own backups, from Backrest.
	c := a.backrest()
	cfg, err := c.GetConfig(ctx)
	var dash backrest.Dashboard
	if err == nil {
		dash, err = c.Dashboard(ctx)
	}
	if err != nil {
		o.Backrest = err.Error()
		add(Problem{Key: "backrest", Level: "bad", Alert: true, Link: "/settings",
			Title:  "SpareRoom can't read Backrest",
			Detail: "Your backups may still be fine; SpareRoom just can't see them. " + err.Error()})
	} else {
		summaries := map[string]backrest.Summary{}
		for _, s := range dash.Plans {
			summaries[s.ID] = s
		}
		for _, r := range cfg.Repos() {
			if strings.HasPrefix(r.ID, backrest.Prefix) && r.Password != "" {
				o.HasPassword = true
			}
		}
		for _, p := range cfg.Plans() {
			v := backupView(p, summaries[p.ID], st.Tests[p.ID], now)
			o.Backups = append(o.Backups, v)
			if v.Health == "bad" {
				add(Problem{Key: "backup:" + p.ID, Level: "bad", Alert: true, Link: "/backups",
					Title: "Backup to " + cap(v.Friend) + " needs attention", Detail: v.Status})
			}
			if v.Managed && v.LastGoodMs > 0 && (st.Tests[p.ID].At.IsZero() || now.Sub(st.Tests[p.ID].At) > testOverdue) {
				add(Problem{Key: "test:" + p.ID, Level: "warn", Link: "/backups",
					Title:  "Test your backup to " + cap(v.Friend),
					Detail: "A test restore proves the backup can actually be opened. It takes a minute."})
			}
		}
	}

	// Friends' backups stored here.
	for _, h := range st.Hosted {
		v := a.hostedView(h, now)
		o.Hosted = append(o.Hosted, v)
		if v.Health != "good" {
			add(Problem{Key: "hosted:" + h.Name + ":" + v.Status, Level: v.Health,
				Alert: v.Usage.Exists && v.Usage.OwnDataset, Link: "/spare-room",
				Title: cap(h.Name) + "'s space in your spare room", Detail: v.Status})
		}
	}

	// Recovery pieces held for friends.
	for _, h := range st.Held {
		v := HeldView{ID: h.ID, Owner: h.Owner, Received: h.Received, ReleaseFrom: h.ReleaseFrom}
		if h.ReleaseFrom != nil && !now.Before(*h.ReleaseFrom) {
			v.Ready, v.Code = true, h.Code
		}
		o.Held = append(o.Held, v)
	}

	// Setup gaps.
	if st.Name == "" || st.TailscaleAddr == "" {
		add(Problem{Key: "setup", Level: "warn", Link: "/settings",
			Title: "Finish setting up", Detail: "Add your name and this machine's Tailscale address."})
	}
	if st.AlertURL == "" {
		add(Problem{Key: "alerts", Level: "warn", Link: "/settings",
			Title: "Turn on alerts", Detail: "Without an alert link, nobody hears about a failed backup."})
	}
	if o.HasPassword && st.Split == nil {
		add(Problem{Key: "recovery", Level: "warn", Link: "/safety",
			Title:  "Protect your backup password",
			Detail: "Print your recovery kit and give recovery pieces to friends, so a lost password isn't lost backups."})
	}
	return o
}

func backupView(p backrest.Plan, s backrest.Summary, test store.Test, now time.Time) BackupView {
	v := BackupView{
		Plan: p.ID, Friend: p.Repo, Paths: p.Paths, Test: test,
		NextMs: int64(s.NextBackupMs), Protected: int64(s.ProtectedBytes),
		Success30d: int64(s.Success30d), Failed30d: int64(s.Failed30d),
		Managed: strings.HasPrefix(p.ID, backrest.Prefix),
	}
	if v.Managed {
		v.Friend = strings.TrimPrefix(p.Repo, backrest.Prefix)
	}

	// Backrest lists recent backups newest first, but go by timestamp rather
	// than rely on the order.
	chart := s.RecentBackups
	var latestMs int64 = -1
	for i := range chart.TimestampMs {
		ts := int64(chart.TimestampMs[i])
		status := ""
		if i < len(chart.Status) {
			status = chart.Status[i]
		}
		if status == "STATUS_SUCCESS" || status == "STATUS_WARNING" {
			v.LastGoodMs = max(v.LastGoodMs, ts)
		}
		if ts > latestMs {
			latestMs, v.LastStatus = ts, status
		}
	}

	lastGood := time.UnixMilli(v.LastGoodMs)
	switch {
	case v.LastStatus == "STATUS_INPROGRESS" || v.LastStatus == "STATUS_PENDING":
		v.Health, v.Status = "good", "Backing up right now."
	case v.LastStatus == "STATUS_ERROR":
		v.Health, v.Status = "bad", "The last backup failed. Open Backrest to see why."
	case v.LastGoodMs == 0 && len(chart.TimestampMs) == 0:
		v.Health, v.Status = "warn", "Waiting for the first backup."
	case v.LastGoodMs == 0:
		v.Health, v.Status = "bad", "No backup has finished yet."
	case now.Sub(lastGood) > backupOverdue:
		v.Health, v.Status = "bad", fmt.Sprintf("Last good backup was %s ago.", ago(now.Sub(lastGood)))
	case v.LastStatus == "STATUS_WARNING":
		v.Health, v.Status = "warn", "Backed up, but some files were skipped. Open Backrest for details."
	default:
		v.Health, v.Status = "good", fmt.Sprintf("Backed up %s ago.", ago(now.Sub(lastGood)))
	}
	return v
}

func (a *App) hostedView(h store.Hosted, now time.Time) HostedView {
	v := HostedView{Name: h.Name, QuotaBytes: h.QuotaBytes, Usage: spare.Scan(a.Incoming, h.Name)}
	v.HasLogin, _ = a.Logins.Has(h.Name)
	u := v.Usage
	switch {
	case !v.HasLogin:
		v.Health, v.Status = "bad", "Their login is missing from rest-server. Make a new invite."
	case !u.Exists:
		v.Health, v.Status = "warn", "Create their folder (a dataset) so they can start. See the steps below."
	case !u.OwnDataset:
		v.Health, v.Status = "warn", "Their folder isn't its own dataset, so their space limit doesn't apply."
	case u.LimitBytes > 0 && u.UsedBytes*100 >= u.LimitBytes*fullWarnPercent:
		v.Health, v.Status = "warn", fmt.Sprintf("Their space is %d%% full.", u.UsedBytes*100/u.LimitBytes)
	case u.LastReceived.IsZero() && now.Sub(h.Added) > receiveOverdue:
		v.Health, v.Status = "warn", "No backup has arrived yet. Check that they joined with your invite."
	case u.LastReceived.IsZero():
		v.Health, v.Status = "good", "Ready. Waiting for their first backup."
	case now.Sub(u.LastReceived) > receiveOverdue:
		v.Health, v.Status = "warn", fmt.Sprintf("Nothing received for %s.", ago(now.Sub(u.LastReceived)))
	default:
		v.Health, v.Status = "good", fmt.Sprintf("Last backup arrived %s ago.", ago(now.Sub(u.LastReceived)))
	}
	return v
}

// checkAndAlert sends an alert for each new problem, at most once a day each.
func (a *App) checkAndAlert(ctx context.Context) error {
	st := a.Store.Get()
	if st.BackrestUser == "" {
		return nil // not set up yet
	}
	a.refreshTests(ctx)
	o := a.buildOverview(ctx)
	now := a.now()

	current := map[string]bool{}
	var toSend []Problem
	for _, p := range o.Problems {
		if !p.Alert {
			continue
		}
		current[p.Key] = true
		if last, ok := st.Alerted[p.Key]; !ok || now.Sub(last) > 24*time.Hour {
			toSend = append(toSend, p)
		}
	}

	sent := map[string]time.Time{}
	var firstErr error
	if st.AlertURL != "" {
		for _, p := range toSend {
			if err := alerts.Send(ctx, st.AlertURL, p.Title, p.Detail); err != nil {
				firstErr = cmpErr(firstErr, err)
				continue
			}
			sent[p.Key] = now
		}
	}

	return cmpErr(firstErr, a.Store.Update(func(s *store.State) error {
		next := map[string]time.Time{}
		for k, t := range s.Alerted {
			if current[k] { // forget fixed problems so a repeat alerts promptly
				next[k] = t
			}
		}
		for k, t := range sent {
			next[k] = t
		}
		s.Alerted = next
		return nil
	}))
}

func cmpErr(a, b error) error {
	if a != nil {
		return a
	}
	return b
}

func ago(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "moments"
	case d < time.Hour:
		return plural(int(d.Minutes()), "minute")
	case d < 48*time.Hour:
		return plural(int(d.Hours()), "hour")
	default:
		return plural(int(d.Hours()/24), "day")
	}
}

func plural(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

// Settings.

func (a *App) getSettings(w http.ResponseWriter, r *http.Request) {
	st := a.Store.Get()
	reply(w, map[string]string{"name": st.Name, "tailscaleAddr": st.TailscaleAddr, "alertUrl": st.AlertURL})
}

func (a *App) saveSettings(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, TailscaleAddr, AlertURL string }
	if !read(w, r, &in) {
		return
	}
	in.Name = trimLower(in.Name)
	in.TailscaleAddr = strings.TrimSpace(in.TailscaleAddr)
	in.AlertURL = strings.TrimSpace(in.AlertURL)
	if in.Name != "" && !validName(in.Name) {
		fail(w, http.StatusBadRequest, "Use a short name: lowercase letters and numbers, like \"judah\".")
		return
	}
	if in.TailscaleAddr != "" && !validAddr(in.TailscaleAddr) {
		fail(w, http.StatusBadRequest, "That doesn't look like a Tailscale address. It usually starts with 100.")
		return
	}
	if err := alerts.Validate(in.AlertURL); err != nil {
		fail(w, http.StatusBadRequest, "Alert link: "+err.Error())
		return
	}
	piecesStale := false
	if err := a.Store.Update(func(st *store.State) error {
		// Recovery pieces carry the alert link they were made with. A new
		// link means friends' pieces would warn the old one, so ask for new pieces.
		if st.AlertURL != in.AlertURL && st.Split != nil {
			st.Split, piecesStale = nil, true
		}
		st.Name, st.TailscaleAddr, st.AlertURL = in.Name, in.TailscaleAddr, in.AlertURL
		return nil
	}); err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	// Always rewrite Backrest's alert hooks (it's harmless to repeat), so an
	// earlier failed update is fixed by simply saving again.
	if err := a.syncHooks(r.Context(), in.AlertURL); err != nil {
		fail(w, http.StatusBadGateway, "Saved, but couldn't update Backrest's alerts. Try saving again. ("+err.Error()+")")
		return
	}
	reply(w, map[string]bool{"ok": true, "piecesStale": piecesStale})
}

func (a *App) testAlert(w http.ResponseWriter, r *http.Request) {
	st := a.Store.Get()
	if err := alerts.Send(r.Context(), st.AlertURL, "SpareRoom test", "Alerts from "+orDefault(st.Name, "your NAS")+" are working."); err != nil {
		fail(w, http.StatusBadGateway, "The test alert didn't go through: "+err.Error())
		return
	}
	reply(w, map[string]bool{"ok": true})
}

// foldersRoot is where the install file mounts the owner's data in Backrest.
const foldersRoot = "/userdata"

func (a *App) folders(w http.ResponseWriter, r *http.Request) {
	names, err := a.backrest().Folders(r.Context(), foldersRoot)
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	paths := []string{}
	for _, n := range names {
		paths = append(paths, foldersRoot+"/"+n)
	}
	reply(w, paths)
}

// cap capitalizes a short name for display: "sam" -> "Sam".
func cap(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}
