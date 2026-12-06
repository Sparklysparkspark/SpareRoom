// Package store keeps SpareRoom's own small state in one JSON file.
//
// Nothing here is needed for backups to run or be restored: repo passwords
// and schedules live in Backrest, friend logins in rest-server's file.
package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type State struct {
	Name          string `json:"name"`          // this person's short name, e.g. "judah"
	TailscaleAddr string `json:"tailscaleAddr"` // this SpareRoom machine's Tailscale IP
	AlertURL      string `json:"alertUrl"`      // ntfy topic or Discord webhook

	// The Backrest login, kept so background checks can run while nobody is signed in.
	BackrestUser     string `json:"backrestUser"`
	BackrestPassword string `json:"backrestPassword"`

	Hosted []Hosted        `json:"hosted"` // friends who store backups here
	Held   []Held          `json:"held"`   // recovery pieces held for friends
	Split  *Split          `json:"split"`  // when this person's password was split, and who got pieces
	Tests  map[string]Test `json:"tests"`  // last test restore per plan ID

	Alerted map[string]time.Time `json:"alerted"` // last time each problem was alerted
}

type Hosted struct {
	Name       string    `json:"name"`
	QuotaBytes int64     `json:"quotaBytes"`
	Added      time.Time `json:"added"`
}

type Held struct {
	ID          string     `json:"id"`
	Owner       string     `json:"owner"`
	Code        string     `json:"code"`
	Received    time.Time  `json:"received"`
	ReleaseFrom *time.Time `json:"releaseFrom,omitempty"` // when the waiting period ends; nil if no release asked
}

type Split struct {
	At      time.Time `json:"at"`
	SetID   string    `json:"setId"`
	Holders []string  `json:"holders"`
}

type Test struct {
	At      time.Time `json:"at"`
	OpID    int64     `json:"opId"`
	Path    string    `json:"path"`
	Status  string    `json:"status"` // running, ok, failed
	Message string    `json:"message,omitempty"`
}

// Store guards the state and writes it to disk on every change.
type Store struct {
	path  string
	mu    sync.Mutex
	state State
}

func Open(path string) (*Store, error) {
	s := &Store{path: path}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &s.state); err != nil {
		return nil, err
	}
	return s, nil
}

// Get returns a copy of the state.
func (s *Store) Get() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return clone(s.state)
}

// Update changes the state and saves it. If change or the save fails, nothing changes.
func (s *Store) Update(change func(*State) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := clone(s.state)
	if err := change(&next); err != nil {
		return err
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err := writeAtomic(s.path, data); err != nil {
		return err
	}
	s.state = next
	return nil
}

func clone(st State) State {
	data, _ := json.Marshal(st)
	var out State
	json.Unmarshal(data, &out)
	return out
}

func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil { // holds the Backrest login
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
