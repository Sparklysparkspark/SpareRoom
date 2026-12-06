// Package alerts sends short messages to the owner's phone or chat.
//
// Two kinds of link are supported:
//   - an ntfy topic URL (https://ntfy.sh/<topic>): phone push, and email if
//     the ntfy server is set up for it
//   - a Discord webhook URL
package alerts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

func isDiscord(u *url.URL) bool {
	return (u.Host == "discord.com" || u.Host == "discordapp.com") && strings.HasPrefix(u.Path, "/api/webhooks/")
}

// Validate checks that link is an https URL we know how to send to.
func Validate(link string) error {
	if link == "" {
		return nil
	}
	u, err := url.Parse(link)
	if err != nil || u.Host == "" {
		return errors.New("that isn't a web link")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && isPrivateHost(u.Hostname())) {
		return errors.New("use an https:// link")
	}
	return nil
}

// isPrivateHost allows plain http for a self-hosted ntfy on the home network.
func isPrivateHost(h string) bool {
	if h == "localhost" || strings.HasSuffix(h, ".local") {
		return true
	}
	ip, err := netip.ParseAddr(h)
	if err != nil {
		return false
	}
	return ip.IsPrivate() || ip.IsLoopback() || netip.MustParsePrefix("100.64.0.0/10").Contains(ip) // Tailscale
}

// client doesn't follow redirects, so a link can't bounce a request elsewhere.
var client = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// Send posts one alert. title is a short headline; message is plain text.
func Send(ctx context.Context, link, title, message string) error {
	if link == "" {
		return errors.New("no alert link set")
	}
	u, err := url.Parse(link)
	if err != nil {
		return err
	}

	var req *http.Request
	if isDiscord(u) {
		body, _ := json.Marshal(map[string]string{"content": "**" + title + "**\n" + message})
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, link, bytes.NewReader(body))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
		}
	} else {
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, link, strings.NewReader(message))
		if err == nil {
			req.Header.Set("Title", title) // ntfy headline
			req.Header.Set("Tags", "house")
		}
	}
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	res, err := client.Do(req.WithContext(ctx))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16))
	if res.StatusCode >= 300 {
		return fmt.Errorf("alert link answered %s", res.Status)
	}
	return nil
}

// BackrestHook returns a Backrest hook that sends failures straight from
// Backrest to the same link, so alerts keep working without SpareRoom.
func BackrestHook(link string, conditions ...string) map[string]any {
	template := "SpareRoom: {{ .Summary }}"
	hook := map[string]any{"conditions": conditions, "onError": "ON_ERROR_IGNORE"}
	if u, err := url.Parse(link); err == nil && isDiscord(u) {
		hook["actionDiscord"] = map[string]any{"webhookUrl": link, "template": template}
	} else {
		hook["actionWebhook"] = map[string]any{"webhookUrl": link, "method": "POST", "template": template}
	}
	return hook
}
