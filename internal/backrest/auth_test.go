package backrest

import "testing"

func TestAuthSwitchedOff(t *testing.T) {
	users := []any{map[string]any{"name": "judah"}}
	cases := []struct {
		name         string
		cfg          Config
		enabled, has bool
	}{
		{"no auth", Config{}, false, false},
		{"on", Config{"auth": map[string]any{"users": users}}, true, true},
		{"user but switched off", Config{"auth": map[string]any{"disabled": true, "users": users}}, false, true},
	}
	for _, c := range cases {
		if c.cfg.AuthEnabled() != c.enabled || c.cfg.HasUsers() != c.has {
			t.Errorf("%s: enabled %v has %v", c.name, c.cfg.AuthEnabled(), c.cfg.HasUsers())
		}
	}
}
