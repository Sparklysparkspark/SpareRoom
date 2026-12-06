package app

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Sparklysparkspark/SpareRoom/internal/alerts"
	"github.com/Sparklysparkspark/SpareRoom/internal/backrest"
	"github.com/Sparklysparkspark/SpareRoom/internal/codes"
	"github.com/Sparklysparkspark/SpareRoom/internal/htpasswd"
	"github.com/Sparklysparkspark/SpareRoom/internal/store"
)

func validName(s string) bool { return htpasswd.ValidName.MatchString(s) }

// alreadyHasRepo spots restic refusing to start a repo that exists, or
// opening one with the wrong password: the "rebuilt my NAS" case.
func alreadyHasRepo(err error) bool {
	msg := strings.ToLower(err.Error())
	for _, s := range []string{"already initialized", "already exists", "wrong password", "no key found"} {
		if strings.Contains(msg, s) {
			return true
		}
	}
	return false
}

var hostnameRe = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9.-]{0,251}[a-zA-Z0-9])?$`)

// validAddr accepts an IP or a hostname, nothing that could change the URL.
func validAddr(s string) bool {
	return net.ParseIP(s) != nil || hostnameRe.MatchString(s)
}

// ---- Own backups ----------------------------------------------------------

func (a *App) runBackup(w http.ResponseWriter, r *http.Request) {
	if err := a.backrest().Backup(r.Context(), r.PathValue("plan")); err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	reply(w, map[string]bool{"ok": true})
}

// testRestore restores one real file from the latest backup into a scratch
// folder. Restic checks every piece it decrypts, so a finished restore proves
// the backup can be opened with the password Backrest has.
func (a *App) testRestore(w http.ResponseWriter, r *http.Request) {
	planID := r.PathValue("plan")
	c := a.backrest()
	cfg, err := c.GetConfig(r.Context())
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	i := slices.IndexFunc(cfg.Plans(), func(p backrest.Plan) bool { return p.ID == planID })
	if i < 0 {
		fail(w, http.StatusNotFound, "no such backup")
		return
	}
	plan := cfg.Plans()[i]

	snaps, err := c.Snapshots(r.Context(), plan.Repo, plan.ID)
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	if len(snaps) == 0 {
		fail(w, http.StatusConflict, "There's no finished backup to test yet.")
		return
	}
	latest := snaps[0]
	for _, s := range snaps {
		if s.UnixTimeMs > latest.UnixTimeMs {
			latest = s
		}
	}

	file, err := pickTestFile(r.Context(), c, plan.Repo, latest)
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	target := path.Join(a.RestoreDir, fmt.Sprintf("%s-%s", planID, a.now().Format("2006-01-02_15-04-05")))
	opID, err := c.Restore(r.Context(), plan.Repo, plan.ID, latest.ID, file, target)
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}

	test := store.Test{At: a.now(), OpID: opID, Path: file, Status: "running"}
	a.Store.Update(func(st *store.State) error {
		if st.Tests == nil {
			st.Tests = map[string]store.Test{}
		}
		st.Tests[planID] = test
		return nil
	})
	reply(w, test)
}

// pickTestFile walks the snapshot a little way and picks a random
// reasonably sized file, so each test checks something different.
func pickTestFile(ctx context.Context, c *backrest.Client, repoID string, snap backrest.Snapshot) (string, error) {
	if len(snap.Paths) == 0 {
		return "", errors.New("the backup has no folders in it")
	}
	queue := slices.Clone(snap.Paths)
	var files []string
	for listed := 0; len(queue) > 0 && listed < 25 && len(files) < 50; listed++ {
		dir := queue[0]
		queue = queue[1:]
		entries, err := c.ListFiles(ctx, repoID, snap.ID, dir)
		if err != nil {
			return "", err
		}
		for _, e := range entries {
			if e.Path == dir {
				continue
			}
			switch {
			case e.Type == "dir":
				queue = append(queue, e.Path)
			case e.Type == "file" && e.Size > 0 && e.Size < 200<<20:
				files = append(files, e.Path)
			}
		}
	}
	if len(files) == 0 {
		return "", errors.New("couldn't find a file to test with in the latest backup")
	}
	return files[rand.IntN(len(files))], nil
}

// refreshTests updates running test restores from Backrest.
func (a *App) refreshTests(ctx context.Context) {
	st := a.Store.Get()
	c := a.backrest()
	for plan, t := range st.Tests {
		if t.Status != "running" {
			continue
		}
		op, err := c.Operation(ctx, t.OpID)
		if err != nil || !op.Done() {
			if a.now().Sub(t.At) > 6*time.Hour {
				t.Status, t.Message = "failed", "The test didn't finish."
			} else {
				continue
			}
		} else if op.Status == "STATUS_SUCCESS" || op.Status == "STATUS_WARNING" {
			t.Status, t.Message = "ok", ""
		} else {
			t.Status, t.Message = "failed", orDefault(op.DisplayMessage, "The restore failed. Open Backrest for details.")
		}
		a.Store.Update(func(s *store.State) error {
			s.Tests[plan] = t
			return nil
		})
	}
}

// ---- Friends storing backups here ----------------------------------------

type inviteReply struct {
	Invite  string `json:"invite"`
	Dataset string `json:"dataset"` // dataset to create, relative to the pool
}

func (a *App) addHosted(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name    string
		QuotaGB int64
	}
	if !read(w, r, &in) {
		return
	}
	in.Name = trimLower(in.Name)
	st := a.Store.Get()
	switch {
	case st.Name == "" || st.TailscaleAddr == "":
		fail(w, http.StatusConflict, "Finish setup first: SpareRoom needs your name and Tailscale address to make an invite.")
		return
	case !validName(in.Name):
		fail(w, http.StatusBadRequest, "Use their short name: lowercase letters and numbers, like \"sam\".")
		return
	case in.Name == st.Name:
		fail(w, http.StatusBadRequest, "That's your own name.")
		return
	case in.QuotaGB < 1 || in.QuotaGB > 1_000_000:
		fail(w, http.StatusBadRequest, "Choose how much space to give, in GB.")
		return
	case slices.ContainsFunc(st.Hosted, func(h store.Hosted) bool { return h.Name == in.Name }):
		fail(w, http.StatusConflict, in.Name+" already has space here. Use \"New invite\" to resend.")
		return
	}

	quota := in.QuotaGB * 1_000_000_000
	invite, err := a.newInvite(in.Name, quota)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := a.Store.Update(func(s *store.State) error {
		s.Hosted = append(s.Hosted, store.Hosted{Name: in.Name, QuotaBytes: quota, Added: a.now()})
		return nil
	}); err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	reply(w, inviteReply{Invite: invite, Dataset: "spareroom/incoming/" + in.Name})
}

// resetHosted makes a new password and invite, for a lost invite or a leak.
func (a *App) resetHosted(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	st := a.Store.Get()
	i := slices.IndexFunc(st.Hosted, func(h store.Hosted) bool { return h.Name == name })
	if i < 0 {
		fail(w, http.StatusNotFound, "no such friend")
		return
	}
	invite, err := a.newInvite(name, st.Hosted[i].QuotaBytes)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	reply(w, inviteReply{Invite: invite, Dataset: "spareroom/incoming/" + name})
}

func (a *App) newInvite(name string, quota int64) (string, error) {
	st := a.Store.Get()
	password := randomToken(24)
	if err := a.Logins.Set(name, password); err != nil {
		return "", fmt.Errorf("couldn't save their login: %w", err)
	}
	return codes.EncodeInvite(codes.Invite{
		V: codes.Version, Host: st.Name, Addr: st.TailscaleAddr,
		User: name, Password: password, QuotaBytes: quota,
	}), nil
}

// removeHosted stops a friend's access. Their stored backups stay until the
// owner deletes the dataset in TrueNAS.
func (a *App) removeHosted(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if err := a.Logins.Remove(name); err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := a.Store.Update(func(s *store.State) error {
		s.Hosted = slices.DeleteFunc(s.Hosted, func(h store.Hosted) bool { return h.Name == name })
		return nil
	}); err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	reply(w, map[string]bool{"ok": true})
}

// ---- Joining a friend's spare room ---------------------------------------

func (a *App) checkJoin(w http.ResponseWriter, r *http.Request) {
	var in struct{ Code string }
	if !read(w, r, &in) {
		return
	}
	inv, err := codes.DecodeInvite(in.Code)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	cfg, err := a.backrest().GetConfig(r.Context())
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	reply(w, map[string]any{
		"host":          inv.Host,
		"user":          inv.User,
		"quotaBytes":    inv.QuotaBytes,
		"needsPassword": existingPassword(cfg) == "",
		"rejoin":        slices.ContainsFunc(cfg.Repos(), func(r backrest.Repo) bool { return r.ID == backrest.Prefix+inv.Host }),
	})
}

// existingPassword returns the backup password already used for SpareRoom
// repos, so every friend gets the same one and the recovery kit stays simple.
func existingPassword(cfg backrest.Config) string {
	for _, r := range cfg.Repos() {
		if strings.HasPrefix(r.ID, backrest.Prefix) && r.Password != "" {
			return r.Password
		}
	}
	return ""
}

func (a *App) join(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code     string
		Folders  []string
		Password string
	}
	if !read(w, r, &in) {
		return
	}
	inv, err := codes.DecodeInvite(in.Code)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if !validName(inv.Host) || !validName(inv.User) || !validAddr(inv.Addr) {
		fail(w, http.StatusBadRequest, "this invite code has invalid details")
		return
	}
	if len(in.Folders) == 0 {
		fail(w, http.StatusBadRequest, "Pick at least one folder to back up.")
		return
	}
	for _, f := range in.Folders {
		if clean := path.Clean(f); clean != f || !strings.HasPrefix(f, foldersRoot+"/") {
			fail(w, http.StatusBadRequest, "Folders must be inside "+foldersRoot+".")
			return
		}
	}

	c := a.backrest()
	cfg, err := c.GetConfig(r.Context())
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	password := existingPassword(cfg)
	if password == "" {
		if len(in.Password) < 12 {
			fail(w, http.StatusBadRequest, "Your backup password needs at least 12 characters.")
			return
		}
		password = in.Password
	}

	alertURL := a.Store.Get().AlertURL
	id := backrest.Prefix + inv.Host
	repo := backrest.Repo{
		ID: id, URI: inv.RepoURL(), Password: password,
		Env: []string{"RESTIC_REST_USERNAME=" + inv.User, "RESTIC_REST_PASSWORD=" + inv.Password},
		// Clear out expired versions weekly, and once a month read back 5% of
		// the stored data to catch damage early.
		PrunePolicy: map[string]any{"schedule": map[string]any{"cron": "0 4 * * 0", "clock": "CLOCK_LOCAL"}, "maxUnusedPercent": 10},
		CheckPolicy: map[string]any{"schedule": map[string]any{"cron": "0 5 1 * *", "clock": "CLOCK_LOCAL"}, "readDataSubsetPercent": 5},
		Hooks:       hooksFor(alertURL, "CONDITION_CHECK_ERROR", "CONDITION_PRUNE_ERROR"),
	}
	if err := c.AddRepo(r.Context(), repo); err != nil {
		if alreadyHasRepo(err) {
			fail(w, http.StatusConflict, "You already have backups at "+cap(inv.Host)+"'s, made with a different password. "+
				"Enter the backup password from your recovery kit (or rebuild it from recovery pieces) instead of a new one.")
			return
		}
		fail(w, http.StatusBadGateway, "Couldn't connect to "+inv.Host+"'s spare room. Check that they shared their SpareRoom machine with you in Tailscale. If they made the invite in the last minute, wait a minute and try again. ("+err.Error()+")")
		return
	}

	plan := backrest.Plan{
		ID: id, Repo: id, Paths: in.Folders,
		Excludes: []string{"**/.zfs", "**/@eaDir", "**/.Trash-*", "**/#recycle", "**/.DS_Store"},
		Schedule: map[string]any{"cron": "0 1 * * *", "clock": "CLOCK_LOCAL"},
		Retention: map[string]any{"policyTimeBucketed": map[string]any{
			"daily": 7, "weekly": 4, "monthly": 12, "yearly": 3,
		}},
		Hooks: hooksFor(alertURL, "CONDITION_SNAPSHOT_ERROR"),
	}
	if err := c.UpsertPlan(r.Context(), plan); err != nil {
		fail(w, http.StatusBadGateway, "Connected, but couldn't save the backup schedule: "+err.Error())
		return
	}
	reply(w, map[string]any{"ok": true, "plan": id})
}

// ---- Alerts inside Backrest ------------------------------------------------

// hookMarker identifies hooks SpareRoom added, so it can replace only those.
const hookMarker = "SpareRoom:"

func hooksFor(alertURL string, conditions ...string) []map[string]any {
	if alertURL == "" {
		return nil
	}
	return []map[string]any{alerts.BackrestHook(alertURL, conditions...)}
}

func isOurHook(h any) bool {
	m, _ := h.(map[string]any)
	for _, k := range []string{"actionWebhook", "actionDiscord"} {
		if act, ok := m[k].(map[string]any); ok {
			if t, _ := act["template"].(string); strings.HasPrefix(t, hookMarker) {
				return true
			}
		}
	}
	return false
}

// syncHooks points SpareRoom's Backrest alert hooks at a new link.
func (a *App) syncHooks(ctx context.Context, alertURL string) error {
	return a.backrest().EditConfig(ctx, func(cfg backrest.Config) error {
		update := func(key string, conditions ...string) {
			items, _ := cfg[key].([]any)
			for _, it := range items {
				m, _ := it.(map[string]any)
				if id, _ := m["id"].(string); !strings.HasPrefix(id, backrest.Prefix) {
					continue
				}
				hooks, _ := m["hooks"].([]any)
				hooks = slices.DeleteFunc(hooks, isOurHook)
				for _, h := range hooksFor(alertURL, conditions...) {
					hooks = append(hooks, h)
				}
				m["hooks"] = hooks
			}
		}
		update("repos", "CONDITION_CHECK_ERROR", "CONDITION_PRUNE_ERROR")
		update("plans", "CONDITION_SNAPSHOT_ERROR")
		return nil
	})
}
