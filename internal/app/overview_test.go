package app

import (
	"testing"
	"time"

	"github.com/Sparklysparkspark/SpareRoom/internal/backrest"
	"github.com/Sparklysparkspark/SpareRoom/internal/store"
)

func TestBackupViewHealth(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	ms := func(d time.Duration) backrest.Int { return backrest.Int(now.Add(-d).UnixMilli()) }
	plan := backrest.Plan{ID: "spareroom-sam", Repo: "spareroom-sam"}

	cases := []struct {
		name   string
		chart  backrest.Chart
		health string
	}{
		// Real Backrest order: newest first.
		{"newest ok, older warning", backrest.Chart{TimestampMs: []backrest.Int{ms(time.Hour), ms(26 * time.Hour)}, Status: []string{"STATUS_SUCCESS", "STATUS_WARNING"}}, "good"},
		{"newest failed", backrest.Chart{TimestampMs: []backrest.Int{ms(time.Hour), ms(26 * time.Hour)}, Status: []string{"STATUS_ERROR", "STATUS_SUCCESS"}}, "bad"},
		{"order doesn't matter", backrest.Chart{TimestampMs: []backrest.Int{ms(26 * time.Hour), ms(time.Hour)}, Status: []string{"STATUS_SUCCESS", "STATUS_ERROR"}}, "bad"},
		{"stale", backrest.Chart{TimestampMs: []backrest.Int{ms(72 * time.Hour)}, Status: []string{"STATUS_SUCCESS"}}, "bad"},
		{"never ran", backrest.Chart{}, "warn"},
		{"running", backrest.Chart{TimestampMs: []backrest.Int{ms(time.Minute)}, Status: []string{"STATUS_INPROGRESS"}}, "good"},
	}
	for _, c := range cases {
		v := backupView(plan, backrest.Summary{RecentBackups: c.chart}, store.Test{}, now)
		if v.Health != c.health {
			t.Errorf("%s: health %s (%s), want %s", c.name, v.Health, v.Status, c.health)
		}
		if v.Friend != "sam" || !v.Managed {
			t.Errorf("%s: friend %q managed %v", c.name, v.Friend, v.Managed)
		}
	}
}
