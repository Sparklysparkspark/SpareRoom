package alerts

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendNtfyStyle(t *testing.T) {
	var gotTitle, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTitle = r.Header.Get("Title")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
	}))
	defer srv.Close()

	if err := Send(context.Background(), srv.URL+"/topic", "Backup failed", "details"); err != nil {
		t.Fatal(err)
	}
	if gotTitle != "Backup failed" || gotBody != "details" {
		t.Fatalf("title %q body %q", gotTitle, gotBody)
	}
}

func TestValidate(t *testing.T) {
	ok := []string{"", "https://ntfy.sh/abc", "https://discord.com/api/webhooks/1/x", "http://192.168.1.5/topic", "http://100.101.1.2/t"}
	bad := []string{"ntfy.sh/abc", "http://ntfy.sh/abc", "javascript:alert(1)", "http://10.example.com/x", "http://100.1.2.3/x"}
	for _, l := range ok {
		if err := Validate(l); err != nil {
			t.Errorf("%q rejected: %v", l, err)
		}
	}
	for _, l := range bad {
		if Validate(l) == nil {
			t.Errorf("%q accepted", l)
		}
	}
}

func TestBackrestHookPicksAction(t *testing.T) {
	if _, ok := BackrestHook("https://discord.com/api/webhooks/1/x", "CONDITION_SNAPSHOT_ERROR")["actionDiscord"]; !ok {
		t.Error("discord link didn't use the Discord action")
	}
	if _, ok := BackrestHook("https://ntfy.sh/x", "CONDITION_SNAPSHOT_ERROR")["actionWebhook"]; !ok {
		t.Error("ntfy link didn't use the webhook action")
	}
}
