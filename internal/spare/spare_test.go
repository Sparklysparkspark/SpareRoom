package spare

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScan(t *testing.T) {
	incoming := t.TempDir()

	if u := Scan(incoming, "nobody"); u.Exists {
		t.Fatal("missing folder reported as existing")
	}

	snaps := filepath.Join(incoming, "sam", "main", "snapshots")
	os.MkdirAll(snaps, 0o700)
	old := time.Now().Add(-48 * time.Hour).Truncate(time.Second)
	newer := time.Now().Add(-1 * time.Hour).Truncate(time.Second)
	for name, ts := range map[string]time.Time{"a": old, "b": newer} {
		p := filepath.Join(snaps, name)
		os.WriteFile(p, nil, 0o600)
		os.Chtimes(p, ts, ts)
	}

	u := Scan(incoming, "sam")
	if !u.Exists {
		t.Fatal("folder not found")
	}
	if u.OwnDataset {
		t.Fatal("plain folder reported as its own dataset")
	}
	if !u.LastReceived.Equal(newer) {
		t.Fatalf("LastReceived = %v, want %v", u.LastReceived, newer)
	}
}
