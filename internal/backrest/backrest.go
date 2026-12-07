// Package backrest talks to Backrest's API (Connect protocol, JSON encoding).
//
// SpareRoom changes Backrest only through this API, so everything it sets up
// is ordinary Backrest config that keeps working if SpareRoom is removed.
package backrest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Prefix marks repos and plans that SpareRoom created: "spareroom-<host>".
const Prefix = "spareroom-"

// ErrUnauthorized means Backrest rejected the username or password.
var ErrUnauthorized = errors.New("backrest: wrong username or password")

// Client calls one Backrest instance with a fixed login.
type Client struct {
	URL      string // e.g. http://host.docker.internal:9898
	Username string
	Password string
	HTTP     *http.Client
}

func (c *Client) call(ctx context.Context, method string, req, resp any) error {
	body := []byte("{}")
	if req != nil {
		var err error
		if body, err = json.Marshal(req); err != nil {
			return err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	r, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(c.URL, "/")+"/v1.Backrest/"+method, bytes.NewReader(body))
	if err != nil {
		return err
	}
	r.Header.Set("Content-Type", "application/json")
	r.SetBasicAuth(c.Username, c.Password)

	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	res, err := hc.Do(r)
	if err != nil {
		return fmt.Errorf("can't reach Backrest: %w", err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil {
		return err
	}
	if res.StatusCode == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	if res.StatusCode != http.StatusOK {
		var e struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(data, &e) == nil && e.Message != "" {
			return fmt.Errorf("backrest: %s", e.Message)
		}
		return fmt.Errorf("backrest: %s %s", method, res.Status)
	}
	if resp == nil {
		return nil
	}
	return json.Unmarshal(data, resp)
}

// Config is Backrest's whole config as raw JSON, so fields SpareRoom doesn't
// know about survive a read-modify-write untouched.
type Config map[string]any

// Repos and Plans return typed views of the config, read only.
func (c Config) Repos() []Repo { return convert[Repo](c["repos"]) }
func (c Config) Plans() []Plan { return convert[Plan](c["plans"]) }

// AuthEnabled reports whether Backrest requires a login.
func (c Config) AuthEnabled() bool {
	a, _ := c["auth"].(map[string]any)
	if a == nil || a["disabled"] == true {
		return false
	}
	return c.HasUsers()
}

// HasUsers reports whether any Backrest login exists, even if switched off.
func (c Config) HasUsers() bool {
	a, _ := c["auth"].(map[string]any)
	users, _ := a["users"].([]any)
	return len(users) > 0
}

func convert[T any](v any) []T {
	data, _ := json.Marshal(v)
	var out []T
	json.Unmarshal(data, &out)
	return out
}

type Repo struct {
	ID            string           `json:"id"`
	URI           string           `json:"uri"`
	GUID          string           `json:"guid,omitempty"`
	Password      string           `json:"password,omitempty"`
	Env           []string         `json:"env,omitempty"`
	PrunePolicy   map[string]any   `json:"prunePolicy,omitempty"`
	CheckPolicy   map[string]any   `json:"checkPolicy,omitempty"`
	Hooks         []map[string]any `json:"hooks,omitempty"`
	AutoUnlock    bool             `json:"autoUnlock,omitempty"`
	CommandPrefix map[string]any   `json:"commandPrefix,omitempty"`
}

// EnvValue returns the value of an env var set on the repo.
func (r Repo) EnvValue(key string) string {
	for _, e := range r.Env {
		if v, ok := strings.CutPrefix(e, key+"="); ok {
			return v
		}
	}
	return ""
}

type Plan struct {
	ID        string           `json:"id"`
	Repo      string           `json:"repo"`
	Paths     []string         `json:"paths"`
	Excludes  []string         `json:"excludes,omitempty"`
	Schedule  map[string]any   `json:"schedule,omitempty"`
	Retention map[string]any   `json:"retention,omitempty"`
	Hooks     []map[string]any `json:"hooks,omitempty"`
}

func (c *Client) GetConfig(ctx context.Context) (Config, error) {
	var cfg Config
	err := c.call(ctx, "GetConfig", nil, &cfg)
	return cfg, err
}

func (c *Client) SetConfig(ctx context.Context, cfg Config) (Config, error) {
	var out Config
	err := c.call(ctx, "SetConfig", cfg, &out)
	return out, err
}

// AddRepo connects to (and if needed creates) a repository. Backrest checks
// that it can reach it, so this doubles as a connection test.
func (c *Client) AddRepo(ctx context.Context, r Repo) error {
	return c.call(ctx, "AddRepo", map[string]any{"repo": r}, nil)
}

// UpsertPlan adds or replaces a plan by ID, retrying if the config changed
// underneath us.
func (c *Client) UpsertPlan(ctx context.Context, p Plan) error {
	return c.EditConfig(ctx, func(cfg Config) error {
		plans, _ := cfg["plans"].([]any)
		var out []any
		for _, existing := range plans {
			if m, _ := existing.(map[string]any); m["id"] != p.ID {
				out = append(out, existing)
			}
		}
		cfg["plans"] = append(out, toMap(p))
		return nil
	})
}

// EditConfig reads the config, applies change, and writes it back. Backrest
// rejects the write if someone else changed the config first; we retry.
func (c *Client) EditConfig(ctx context.Context, change func(Config) error) error {
	var err error
	for range 3 {
		var cfg Config
		if cfg, err = c.GetConfig(ctx); err != nil {
			return err
		}
		if err = change(cfg); err != nil {
			return err
		}
		if _, err = c.SetConfig(ctx, cfg); err == nil || !strings.Contains(err.Error(), "modno") {
			return err
		}
	}
	return err
}

func toMap(v any) map[string]any {
	data, _ := json.Marshal(v)
	var m map[string]any
	json.Unmarshal(data, &m)
	return m
}

// Summary is one plan's or repo's 30-day record.
type Summary struct {
	ID             string `json:"id"`
	Failed30d      Int    `json:"backupsFailed30days"`
	Warning30d     Int    `json:"backupsWarningLast30days"`
	Success30d     Int    `json:"backupsSuccessLast30days"`
	TotalSnapshots Int    `json:"totalSnapshots"`
	NextBackupMs   Int    `json:"nextBackupTimeMs"`
	ProtectedBytes Int    `json:"protectedBytes"`
	BytesAdded30d  Int    `json:"bytesAddedLast30days"`
	RecentBackups  Chart  `json:"recentBackups"`
}

type Chart struct {
	TimestampMs []Int    `json:"timestampMs"`
	Status      []string `json:"status"`
	BytesAdded  []Int    `json:"bytesAdded"`
}

type Dashboard struct {
	Repos []Summary `json:"repoSummaries"`
	Plans []Summary `json:"planSummaries"`
}

func (c *Client) Dashboard(ctx context.Context) (Dashboard, error) {
	var d Dashboard
	err := c.call(ctx, "GetSummaryDashboard", nil, &d)
	return d, err
}

type Snapshot struct {
	ID         string   `json:"id"`
	UnixTimeMs Int      `json:"unixTimeMs"`
	Paths      []string `json:"paths"`
}

func (c *Client) Snapshots(ctx context.Context, repoID, planID string) ([]Snapshot, error) {
	var out struct {
		Snapshots []Snapshot `json:"snapshots"`
	}
	err := c.call(ctx, "ListSnapshots", map[string]string{"repoId": repoID, "planId": planID}, &out)
	return out.Snapshots, err
}

type Entry struct {
	Name string `json:"name"`
	Type string `json:"type"` // "file" or "dir"
	Path string `json:"path"`
	Size Int    `json:"size"`
}

func (c *Client) ListFiles(ctx context.Context, repoID, snapshotID, path string) ([]Entry, error) {
	var out struct {
		Entries []Entry `json:"entries"`
	}
	err := c.call(ctx, "ListSnapshotFiles",
		map[string]string{"repoId": repoID, "snapshotId": snapshotID, "path": path}, &out)
	return out.Entries, err
}

// Restore starts restoring path from a snapshot into target (a path inside
// the Backrest container). It returns the operation ID to watch.
func (c *Client) Restore(ctx context.Context, repoID, planID, snapshotID, path, target string) (int64, error) {
	var out struct {
		ID Int `json:"operationId"`
	}
	err := c.call(ctx, "Restore", map[string]string{
		"repoId": repoID, "planId": planID, "snapshotId": snapshotID, "path": path, "target": target,
	}, &out)
	return int64(out.ID), err
}

// Backup starts a backup of the plan now.
func (c *Client) Backup(ctx context.Context, planID string) error {
	return c.call(ctx, "Backup", map[string]string{"value": planID}, nil)
}

type Operation struct {
	ID             Int    `json:"id"`
	PlanID         string `json:"planId"`
	RepoID         string `json:"repoId"`
	Status         string `json:"status"`
	StartMs        Int    `json:"unixTimeStartMs"`
	EndMs          Int    `json:"unixTimeEndMs"`
	DisplayMessage string `json:"displayMessage"`
}

// Done reports whether the operation has finished, one way or another.
func (o Operation) Done() bool {
	switch o.Status {
	case "STATUS_SUCCESS", "STATUS_WARNING", "STATUS_ERROR", "STATUS_SYSTEM_CANCELLED", "STATUS_USER_CANCELLED":
		return true
	}
	return false
}

func (c *Client) Operation(ctx context.Context, id int64) (Operation, error) {
	var out struct {
		Operations []Operation `json:"operations"`
	}
	err := c.call(ctx, "GetOperations",
		map[string]any{"selector": map[string]any{"ids": []string{strconv.FormatInt(id, 10)}}}, &out)
	if err == nil && len(out.Operations) == 0 {
		err = errors.New("backrest: operation not found")
	}
	if err != nil {
		return Operation{}, err
	}
	return out.Operations[0], nil
}

// Folders lists folders under dir that Backrest can see (for picking what to back up).
func (c *Client) Folders(ctx context.Context, dir string) ([]string, error) {
	var out struct {
		Values []string `json:"values"`
	}
	err := c.call(ctx, "PathAutocomplete", map[string]string{"value": dir}, &out)
	return out.Values, err
}

// Int reads protobuf JSON int64s, which arrive as strings.
type Int int64

func (i *Int) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		*i = 0
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	*i = Int(n)
	return err
}
