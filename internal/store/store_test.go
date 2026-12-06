package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestUpdatePersistsAndRollsBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Update(func(st *State) error {
		st.Name = "judah"
		st.Hosted = append(st.Hosted, Hosted{Name: "sam", QuotaBytes: 5})
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// A failed change leaves everything as it was.
	s.Update(func(st *State) error {
		st.Name = "oops"
		return errors.New("no")
	})

	again, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	got := again.Get()
	if got.Name != "judah" || len(got.Hosted) != 1 || got.Hosted[0].Name != "sam" {
		t.Fatalf("reloaded %+v", got)
	}

	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("state file mode %v, want 0600", info.Mode().Perm())
	}
}

func TestGetReturnsCopy(t *testing.T) {
	s, _ := Open(filepath.Join(t.TempDir(), "state.json"))
	s.Update(func(st *State) error { st.Hosted = []Hosted{{Name: "a"}}; return nil })
	c := s.Get()
	c.Hosted[0].Name = "changed"
	if s.Get().Hosted[0].Name != "a" {
		t.Fatal("Get leaked internal state")
	}
}
