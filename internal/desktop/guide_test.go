package desktop

import (
	"context"
	"lutradesign/internal/setup"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSetupPage(t *testing.T) {
	for _, mac := range []bool{false, true} {
		var g guide
		g.status.Store("ready")
		addr := "127.0.0.1:3456"
		token := strings.Repeat("a", 48)
		h, e := g.handler(addr, token, "0.12.0", "设计 <file>/manifest.json", mac)
		if e != nil {
			t.Fatal(e)
		}
		for _, tc := range []struct {
			path, method, origin, host string
			code                       int
		}{
			{"", "GET", "", addr, 200}, {"state", "GET", "", addr, 200}, {"state", "POST", "", addr, 404}, {"state", "GET", "https://example.org", addr, 404}, {"state", "GET", "", "other", 404}, {"unknown", "GET", "", addr, 404}, {"../", "GET", "", addr, 404},
		} {
			w := httptest.NewRecorder()
			r := httptest.NewRequest(tc.method, "http://"+addr+"/"+token+"/"+tc.path, nil)
			r.Host = tc.host
			r.Header.Set("Origin", tc.origin)
			h.ServeHTTP(w, r)
			if w.Code != tc.code {
				t.Fatal(tc, w.Code)
			}
			s := w.Body.String()
			if tc.code == 200 && tc.path == "" {
				if strings.Contains(s, "<file>") || !strings.Contains(s, "&lt;file&gt;") || strings.Contains(s, "⌘ ⇧ G") != mac || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
					t.Fatal("unsafe or incorrect onboarding")
				}
			}
			if tc.code == 200 && tc.path == "state" && strings.TrimSpace(s) != `{"state":"ready"}` {
				t.Fatal(s)
			}
		}
	}
}
func TestMonitorInstalled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var state string
	monitor(ctx, setup.Paths{}, "v", func() string { return "ready" }, func(v string) { state = v; cancel() })
	if state != "ready" {
		t.Fatal(state)
	}
}
