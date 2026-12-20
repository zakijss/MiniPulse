package main

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

// MagicDNS short names are on the tailnet too: http://nas:8080 must go
// through MiniScale's proxy, as in every other app.
func TestTailnetShortNames(t *testing.T) {
	for h, want := range map[string]bool{"nas": true, "homeserver": true, "localhost": false, "speed.cloudflare.com": false} {
		if isTailnet(h) != want {
			t.Errorf("isTailnet(%q) != %v", h, want)
		}
	}
}

// Tailnet addresses go through MiniScale's proxy whichever network it
// runs (Tailscale, WireGuard or NetBird), and direct when it is off.
func TestProxyFollowsMiniScale(t *testing.T) {
	old := miniscaleRun
	miniscaleRun = t.TempDir()
	t.Cleanup(func() { miniscaleRun = old })
	t.Setenv("MINIDECK_HTTP_PROXY", "127.0.0.1:1056")
	req := func(u string) *http.Request {
		r, _ := http.NewRequest("GET", u, nil)
		return r
	}
	if p, _ := tailnetProxy(req("http://100.101.102.103/")); p != nil {
		t.Errorf("MiniScale off, but proxied through %v", p)
	}
	for _, sock := range []string{"tailscaled.sock", "wg.sock", "netbird.sock"} {
		f := filepath.Join(miniscaleRun, sock)
		os.WriteFile(f, nil, 0o600)
		if p, _ := tailnetProxy(req("http://100.101.102.103/")); p == nil || p.Host != "127.0.0.1:1056" {
			t.Errorf("%s: proxy %v", sock, p)
		}
		if p, _ := tailnetProxy(req("https://speed.cloudflare.com/")); p != nil {
			t.Errorf("%s: Cloudflare proxied through %v", sock, p)
		}
		os.Remove(f)
	}
}
