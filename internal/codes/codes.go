// Package codes turns invites and recovery pieces into text people can paste
// into a chat message. Codes carry a version so newer SpareRooms can refuse
// codes they don't understand instead of guessing.
package codes

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/Sparklysparkspark/SpareRoom/internal/alerts"
)

// invitePassword is what SpareRoom generates. Anything else is refused,
// because Backrest expands ${VARS} in repo settings.
var invitePassword = regexp.MustCompile(`^[A-Za-z0-9_-]{16,128}$`)

// Version is the code format this build reads and writes.
const Version = 1

const (
	invitePrefix = "SPAREROOM-INVITE-"
	piecePrefix  = "SPAREROOM-PIECE-"
)

// Invite lets a friend store backups on the host's NAS.
type Invite struct {
	V          int    `json:"v"`
	Host       string `json:"host"`       // host's name, e.g. "judah"
	Addr       string `json:"addr"`       // host's Tailscale IP or name
	User       string `json:"user"`       // the friend's login name on the host
	Password   string `json:"password"`   // the friend's login password on the host
	QuotaBytes int64  `json:"quotaBytes"` // space offered
}

// RepoURL is where the friend's restic repository lives.
func (i Invite) RepoURL() string {
	return fmt.Sprintf("rest:http://%s:8000/%s/main", i.Addr, i.User)
}

// Piece is one part of someone's backup password, held by a friend.
type Piece struct {
	V        int    `json:"v"`
	Owner    string `json:"owner"`    // whose password this is part of
	SetID    string `json:"setId"`    // pieces only combine with others from the same split
	X        byte   `json:"x"`        // share position
	Y        []byte `json:"y"`        // share data
	Need     int    `json:"need"`     // pieces needed to rebuild
	AlertURL string `json:"alertUrl"` // where to warn the owner when a release starts
}

func EncodeInvite(i Invite) string { return encode(invitePrefix, i) }
func EncodePiece(p Piece) string   { return encode(piecePrefix, p) }

func DecodeInvite(s string) (Invite, error) {
	var i Invite
	if err := decode(invitePrefix, s, &i); err != nil {
		return i, err
	}
	if i.V != Version {
		return i, versionErr(i.V)
	}
	if i.Host == "" || i.Addr == "" || i.User == "" || i.Password == "" {
		return i, errors.New("this invite code is incomplete")
	}
	if !invitePassword.MatchString(i.Password) {
		return i, errors.New("this invite code has an invalid password; ask for a new invite")
	}
	return i, nil
}

func DecodePiece(s string) (Piece, error) {
	var p Piece
	if err := decode(piecePrefix, s, &p); err != nil {
		return p, err
	}
	if p.V != Version {
		return p, versionErr(p.V)
	}
	if p.Owner == "" || p.SetID == "" || p.X == 0 || len(p.Y) == 0 || p.Need < 2 {
		return p, errors.New("this recovery piece is incomplete")
	}
	if p.AlertURL == "" || alerts.Validate(p.AlertURL) != nil {
		return p, errors.New("this recovery piece has an invalid alert link")
	}
	return p, nil
}

func encode(prefix string, v any) string {
	data, _ := json.Marshal(v)
	return prefix + base64.RawURLEncoding.EncodeToString(data)
}

func decode(prefix, s string, v any) error {
	s = strings.Join(strings.Fields(s), "") // tolerate line breaks from chat apps
	body, ok := strings.CutPrefix(s, prefix)
	if !ok {
		if strings.HasPrefix(s, "SPAREROOM-") {
			return errors.New("that's a different kind of SpareRoom code")
		}
		return errors.New("that doesn't look like a SpareRoom code")
	}
	data, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil {
		return errors.New("the code is damaged; copy it again in full")
	}
	if err := json.Unmarshal(data, v); err != nil {
		return errors.New("the code is damaged; copy it again in full")
	}
	return nil
}

func versionErr(v int) error {
	if v > Version {
		return errors.New("this code was made by a newer SpareRoom; update yours first")
	}
	return errors.New("this code was made by an older SpareRoom and can't be used")
}
