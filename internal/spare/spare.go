// Package spare looks at friends' backups stored on this NAS (read only).
package spare

import (
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Usage describes one friend's folder under the incoming dataset.
type Usage struct {
	Exists       bool      `json:"exists"`
	OwnDataset   bool      `json:"ownDataset"` // a separate ZFS dataset, so its quota applies
	UsedBytes    int64     `json:"usedBytes"`
	LimitBytes   int64     `json:"limitBytes"` // the dataset's size as seen by df; equals the refquota when set
	LastReceived time.Time `json:"lastReceived"`
}

// Scan inspects incoming/<name>. It never reads backup contents, only sizes
// and file times.
func Scan(incoming, name string) Usage {
	dir := filepath.Join(incoming, name)
	var u Usage
	dirStat, err := os.Stat(dir)
	if err != nil || !dirStat.IsDir() {
		return u
	}
	u.Exists = true
	u.OwnDataset = device(dir) != device(incoming)

	var fs syscall.Statfs_t
	if syscall.Statfs(dir, &fs) == nil && u.OwnDataset {
		bsize := int64(fs.Bsize)
		u.LimitBytes = int64(fs.Blocks) * bsize
		u.UsedBytes = (int64(fs.Blocks) - int64(fs.Bfree)) * bsize
	}

	// A finished backup writes a file into <repo>/snapshots.
	snaps, _ := filepath.Glob(filepath.Join(dir, "*", "snapshots", "*"))
	for _, s := range snaps {
		if info, err := os.Stat(s); err == nil && info.ModTime().After(u.LastReceived) {
			u.LastReceived = info.ModTime()
		}
	}
	return u
}

func device(path string) uint64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return uint64(st.Dev)
	}
	return 0
}
