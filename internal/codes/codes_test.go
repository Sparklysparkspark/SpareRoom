package codes

import (
	"strings"
	"testing"
)

func TestInviteRoundTrip(t *testing.T) {
	in := Invite{V: Version, Host: "judah", Addr: "100.64.1.2", User: "sam", Password: "f_aPtFvnbaoNiEYbLBvMJJuu", QuotaBytes: 2e12}
	code := EncodeInvite(in)
	// Chat apps wrap long text; the code must survive that.
	wrapped := code[:20] + "\n " + code[20:]
	out, err := DecodeInvite(wrapped)
	if err != nil {
		t.Fatal(err)
	}
	if out != in {
		t.Fatalf("got %+v", out)
	}
	if got := out.RepoURL(); got != "rest:http://100.64.1.2:8000/sam/main" {
		t.Fatalf("RepoURL = %s", got)
	}
}

func TestDecodeErrors(t *testing.T) {
	piece := EncodePiece(Piece{V: Version, Owner: "a", SetID: "s", X: 1, Y: []byte{1}, Need: 2, AlertURL: "https://ntfy.sh/x"})
	newer := EncodeInvite(Invite{V: Version + 1, Host: "h", Addr: "a", User: "u", Password: "p"})
	envTrick := EncodeInvite(Invite{V: Version, Host: "h", Addr: "a", User: "u", Password: "${AWS_SECRET_ACCESS_KEY}"})
	cases := map[string]string{
		"hello":                    "doesn't look like",
		piece:                      "different kind",
		invitePrefix + "!!!":       "damaged",
		newer:                      "newer SpareRoom",
		EncodeInvite(Invite{V: 1}): "incomplete",
		envTrick:                   "invalid password",
	}
	for code, want := range cases {
		_, err := DecodeInvite(code)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%.30s: got %v, want %q", code, err, want)
		}
	}
}

func TestPieceRoundTrip(t *testing.T) {
	p := Piece{V: Version, Owner: "judah", SetID: "abc", X: 2, Y: []byte{9, 8, 7}, Need: 2, AlertURL: "https://ntfy.sh/x"}
	got, err := DecodePiece(EncodePiece(p))
	if err != nil {
		t.Fatal(err)
	}
	p.AlertURL = "http://example.com/admin" // plain http to a public host
	if _, err := DecodePiece(EncodePiece(p)); err == nil {
		t.Error("piece with an unsafe alert link accepted")
	}
	p.AlertURL = "https://ntfy.sh/x"
	if got.Owner != p.Owner || got.X != 2 || string(got.Y) != string(p.Y) || got.AlertURL != p.AlertURL {
		t.Fatalf("got %+v", got)
	}
}
