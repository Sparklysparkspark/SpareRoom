package app

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/Sparklysparkspark/SpareRoom/internal/alerts"
	"github.com/Sparklysparkspark/SpareRoom/internal/backrest"
	"github.com/Sparklysparkspark/SpareRoom/internal/codes"
	"github.com/Sparklysparkspark/SpareRoom/internal/shamir"
	"github.com/Sparklysparkspark/SpareRoom/internal/store"
)

type kitDestination struct {
	Friend   string `json:"friend"`
	URI      string `json:"uri"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// kit returns everything needed to restore without SpareRoom, for printing.
// It asks for the Backrest password again because it reveals secrets.
func (a *App) kit(w http.ResponseWriter, r *http.Request) {
	var in struct{ Password string }
	if !read(w, r, &in) {
		return
	}
	if !a.checkPassword(in.Password) {
		fail(w, http.StatusUnauthorized, "That isn't your Backrest password.")
		return
	}
	cfg, err := a.backrest().GetConfig(r.Context())
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	var dests []kitDestination
	for _, repo := range cfg.Repos() {
		if !strings.HasPrefix(repo.ID, backrest.Prefix) {
			continue
		}
		dests = append(dests, kitDestination{
			Friend:   strings.TrimPrefix(repo.ID, backrest.Prefix),
			URI:      repo.URI,
			Username: repo.EnvValue("RESTIC_REST_USERNAME"),
			Password: repo.EnvValue("RESTIC_REST_PASSWORD"),
		})
	}
	password := existingPassword(cfg)
	if password == "" {
		fail(w, http.StatusConflict, "You aren't backing up to a friend yet, so there's nothing to put in a kit.")
		return
	}
	reply(w, map[string]any{
		"name":           a.Store.Get().Name,
		"backupPassword": password,
		"destinations":   dests,
		"made":           a.now(),
	})
}

// split cuts the backup password into 3 pieces, any 2 of which rebuild it.
// SpareRoom doesn't keep the pieces; the owner sends one to each friend.
func (a *App) split(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password string
		Holders  []string
	}
	if !read(w, r, &in) {
		return
	}
	if !a.checkPassword(in.Password) {
		fail(w, http.StatusUnauthorized, "That isn't your Backrest password.")
		return
	}
	st := a.Store.Get()
	if st.AlertURL == "" {
		fail(w, http.StatusConflict, "Set up alerts first. If someone starts recovering your password, the alert is how you'd find out.")
		return
	}
	holders := make([]string, 0, len(in.Holders))
	for _, h := range in.Holders {
		h = trimLower(h)
		if !validName(h) || h == st.Name || slices.Contains(holders, h) {
			fail(w, http.StatusBadRequest, "Pick 3 different friends, by short name.")
			return
		}
		holders = append(holders, h)
	}
	if len(holders) != 3 {
		fail(w, http.StatusBadRequest, "Pick 3 different friends, by short name.")
		return
	}

	cfg, err := a.backrest().GetConfig(r.Context())
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	secret := existingPassword(cfg)
	if secret == "" {
		fail(w, http.StatusConflict, "You don't have a backup password yet. Join a friend's spare room first.")
		return
	}

	shares, err := shamir.Split([]byte(secret), len(holders), 2)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	setID := randomHex(6)
	type piece struct {
		Holder string `json:"holder"`
		Code   string `json:"code"`
	}
	var out []piece
	for i, s := range shares {
		out = append(out, piece{Holder: holders[i], Code: codes.EncodePiece(codes.Piece{
			V: codes.Version, Owner: st.Name, SetID: setID, X: s.X, Y: s.Y, Need: 2, AlertURL: st.AlertURL,
		})})
	}
	if err := a.Store.Update(func(s *store.State) error {
		s.Split = &store.Split{At: a.now(), SetID: setID, Holders: holders}
		return nil
	}); err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	reply(w, map[string]any{"pieces": out})
}

// hold stores a piece a friend sent us.
func (a *App) hold(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code    string
		Replace bool // confirmed: replace a piece from an older split
	}
	if !read(w, r, &in) {
		return
	}
	code := strings.Join(strings.Fields(in.Code), "")
	p, err := codes.DecodePiece(code)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if p.Owner == a.Store.Get().Name {
		fail(w, http.StatusBadRequest, "That's a piece of your own password. Send it to a friend instead.")
		return
	}
	errOther := errors.New("other split")
	err = a.Store.Update(func(s *store.State) error {
		for _, h := range s.Held {
			if hp, _ := codes.DecodePiece(h.Code); h.Owner == p.Owner {
				if hp.SetID == p.SetID {
					return nil // already holding this exact split
				}
				if !in.Replace {
					return errOther
				}
			}
		}
		s.Held = slices.DeleteFunc(s.Held, func(h store.Held) bool { return h.Owner == p.Owner })
		s.Held = append(s.Held, store.Held{ID: randomHex(6), Owner: p.Owner, Code: code, Received: a.now()})
		return nil
	})
	if errors.Is(err, errOther) {
		fail(w, http.StatusConflict, "You already hold a different piece for "+cap(p.Owner)+
			". Only replace it if "+cap(p.Owner)+" told you they made new pieces; an old piece pasted by mistake would break their recovery.")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	reply(w, map[string]string{"owner": p.Owner})
}

func (a *App) findHeld(w http.ResponseWriter, r *http.Request) (store.Held, bool) {
	id := r.PathValue("id")
	for _, h := range a.Store.Get().Held {
		if h.ID == id {
			return h, true
		}
	}
	fail(w, http.StatusNotFound, "no such piece")
	return store.Held{}, false
}

// release starts the 72-hour wait and warns the owner right away, so a
// stranger pretending to be them has time to be noticed.
func (a *App) release(w http.ResponseWriter, r *http.Request) {
	h, ok := a.findHeld(w, r)
	if !ok {
		return
	}
	if h.ReleaseFrom != nil {
		reply(w, map[string]any{"releaseFrom": h.ReleaseFrom})
		return
	}
	p, err := codes.DecodePiece(h.Code)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	from := a.now().Add(releaseWait)
	if err := a.Store.Update(func(s *store.State) error {
		for i := range s.Held {
			if s.Held[i].ID == h.ID {
				s.Held[i].ReleaseFrom = &from
			}
		}
		return nil
	}); err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}

	me := orDefault(cap(a.Store.Get().Name), "A friend")
	msg := fmt.Sprintf("%s was asked to release their piece of your SpareRoom backup password. "+
		"It unlocks on %s. If you didn't ask for this, contact %s now so they can cancel it.",
		me, from.Format("Mon Jan 2 at 3:04 PM"), me)
	warning := ""
	if err := alerts.Send(r.Context(), p.AlertURL, "Password recovery started", msg); err != nil {
		warning = "Couldn't send the alert to " + cap(p.Owner) + " (" + err.Error() + "). Tell them yourself, another way."
	}
	reply(w, map[string]any{"releaseFrom": from, "warning": warning})
}

func (a *App) cancelRelease(w http.ResponseWriter, r *http.Request) {
	h, ok := a.findHeld(w, r)
	if !ok {
		return
	}
	a.Store.Update(func(s *store.State) error {
		for i := range s.Held {
			if s.Held[i].ID == h.ID {
				s.Held[i].ReleaseFrom = nil
			}
		}
		return nil
	})
	reply(w, map[string]bool{"ok": true})
}

func (a *App) removeHeld(w http.ResponseWriter, r *http.Request) {
	h, ok := a.findHeld(w, r)
	if !ok {
		return
	}
	a.Store.Update(func(s *store.State) error {
		s.Held = slices.DeleteFunc(s.Held, func(x store.Held) bool { return x.ID == h.ID })
		return nil
	})
	reply(w, map[string]bool{"ok": true})
}

// combine rebuilds a password from pieces friends sent back.
func (a *App) combine(w http.ResponseWriter, r *http.Request) {
	var in struct{ Codes []string }
	if !read(w, r, &in) {
		return
	}
	var pieces []codes.Piece
	for _, c := range in.Codes {
		if strings.TrimSpace(c) == "" {
			continue
		}
		p, err := codes.DecodePiece(c)
		if err != nil {
			fail(w, http.StatusBadRequest, err.Error())
			return
		}
		pieces = append(pieces, p)
	}
	if len(pieces) < 2 {
		fail(w, http.StatusBadRequest, "Paste at least 2 pieces.")
		return
	}
	first := pieces[0]
	shares := make([]shamir.Share, 0, len(pieces))
	for _, p := range pieces {
		if p.Owner != first.Owner || p.SetID != first.SetID {
			fail(w, http.StatusBadRequest, "These pieces come from different splits. Ask friends for pieces from the same one.")
			return
		}
		shares = append(shares, shamir.Share{X: p.X, Y: p.Y})
	}
	if len(shares) < first.Need {
		fail(w, http.StatusBadRequest, fmt.Sprintf("You need %d pieces.", first.Need))
		return
	}
	secret, err := shamir.Combine(shares)
	if err != nil {
		fail(w, http.StatusBadRequest, "Those pieces don't fit together: "+err.Error())
		return
	}
	reply(w, map[string]string{"owner": first.Owner, "password": string(secret)})
}
