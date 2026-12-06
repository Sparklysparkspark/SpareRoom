package htpasswd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestSetRemoveKeepsOtherLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".htpasswd")
	os.WriteFile(path, []byte("manual:$2y$05$abc\n"), 0o640)
	f := &File{Path: path}

	pw := "0123456789abcdefXYZ"
	if err := f.Set("sam", pw); err != nil {
		t.Fatal(err)
	}
	if err := f.Set("sam", pw+"2"); err != nil { // replace, not duplicate
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 || lines[0] != "manual:$2y$05$abc" {
		t.Fatalf("unexpected file:\n%s", data)
	}
	hash := strings.TrimPrefix(lines[1], "sam:")
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw+"2")) != nil {
		t.Fatal("stored hash doesn't match the new password")
	}
	if ok, _ := f.Has("sam"); !ok {
		t.Fatal("Has(sam) = false")
	}

	if err := f.Remove("sam"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := f.Has("sam"); ok {
		t.Fatal("sam still present")
	}
	if ok, _ := f.Has("manual"); !ok {
		t.Fatal("manual line was lost")
	}
}

func TestRejectsBadNames(t *testing.T) {
	f := &File{Path: filepath.Join(t.TempDir(), ".htpasswd")}
	for _, name := range []string{"", "Sam", "../x", "a:b", "sam smith"} {
		if err := f.Set(name, "0123456789abcdefXYZ"); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
}
