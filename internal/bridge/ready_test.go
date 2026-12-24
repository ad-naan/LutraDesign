package bridge

import (
	"os"
	"testing"
	"time"
)

func TestActiveBuild(t *testing.T) {
	key := Key()
	h, err := Start("127.0.0.1:0", key)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	addr := h.server.Addr
	if !Running(addr, key, exe) || Running(addr, key, "wrong.exe") || Running(addr, Key(), exe) {
		t.Fatal("live installation identity mismatch")
	}
	if h.State() != "waiting_for_plugin" {
		t.Fatal("probe counted as a plugin")
	}
	h.RequireVersion("current")
	for _, want := range []string{"waiting", "outdated", "ready"} {
		if want != "waiting" {
			h.mu.Lock()
			d := h.touch("doc", true, false, time.Now())
			if want == "ready" {
				d.version = "current"
			}
			h.mu.Unlock()
		}
		if ok, state := probeState(addr, key, exe); !ok || state != want {
			t.Fatalf("%t %s", ok, state)
		}
	}
}
