package shamir

import (
	"bytes"
	"testing"
)

func TestFieldInverse(t *testing.T) {
	for b := 1; b < 256; b++ {
		if got := mul(byte(b), div(1, byte(b))); got != 1 {
			t.Fatalf("%d * inv(%d) = %d, want 1", b, b, got)
		}
	}
}

func TestSplitCombineEveryPair(t *testing.T) {
	secret := []byte("correct horse battery staple")
	shares, err := Split(secret, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	pairs := [][2]int{{0, 1}, {0, 2}, {1, 2}, {2, 0}}
	for _, p := range pairs {
		got, err := Combine([]Share{shares[p[0]], shares[p[1]]})
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, secret) {
			t.Errorf("pair %v rebuilt %q", p, got)
		}
	}
	all, _ := Combine(shares)
	if !bytes.Equal(all, secret) {
		t.Errorf("all three rebuilt %q", all)
	}
}

func TestOneShareRevealsNothingObvious(t *testing.T) {
	secret := bytes.Repeat([]byte{'a'}, 64)
	shares, _ := Split(secret, 3, 2)
	if bytes.Equal(shares[0].Y, secret) {
		t.Fatal("share equals the secret")
	}
}

func TestBadInput(t *testing.T) {
	if _, err := Split(nil, 3, 2); err == nil {
		t.Error("empty secret accepted")
	}
	if _, err := Split([]byte("x"), 1, 2); err == nil {
		t.Error("n < threshold accepted")
	}
	s, _ := Split([]byte("x"), 3, 2)
	if _, err := Combine([]Share{s[0], s[0]}); err == nil {
		t.Error("duplicate shares accepted")
	}
}
