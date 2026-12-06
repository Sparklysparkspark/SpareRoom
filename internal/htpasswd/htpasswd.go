// Package htpasswd edits rest-server's login file. rest-server re-reads the
// file within 30 seconds of a change, so no restart is needed.
package htpasswd

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

// ValidName matches names rest-server accepts and that are safe as folder names.
var ValidName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)

// File is an htpasswd file on disk. Lines SpareRoom doesn't manage are kept.
type File struct {
	Path string
	mu   sync.Mutex
}

// Set adds the user or replaces their password.
func (f *File) Set(user, password string) error {
	if !ValidName.MatchString(user) {
		return fmt.Errorf("invalid name %q", user)
	}
	if len(password) < 16 {
		return errors.New("password too short")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return f.edit(func(lines []string) []string {
		out := without(lines, user)
		return append(out, user+":"+string(hash))
	})
}

// Remove deletes the user's login. Their stored data is not touched.
func (f *File) Remove(user string) error {
	return f.edit(func(lines []string) []string { return without(lines, user) })
}

// Has reports whether the user has a login.
func (f *File) Has(user string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	lines, err := f.read()
	if err != nil {
		return false, err
	}
	return len(without(lines, user)) != len(lines), nil
}

func (f *File) edit(change func([]string) []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	lines, err := f.read()
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	for _, l := range change(lines) {
		buf.WriteString(l + "\n")
	}
	return writeAtomic(f.Path, buf.Bytes())
}

func (f *File) read() ([]string, error) {
	data, err := os.ReadFile(f.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var lines []string
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		if l := strings.TrimSpace(sc.Text()); l != "" {
			lines = append(lines, l)
		}
	}
	return lines, sc.Err()
}

func without(lines []string, user string) []string {
	var out []string
	for _, l := range lines {
		if !strings.HasPrefix(l, user+":") {
			out = append(out, l)
		}
	}
	return out
}

// writeAtomic writes to a temp file and renames it into place, so rest-server
// never reads a half-written file.
func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".htpasswd-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o640); err != nil {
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
