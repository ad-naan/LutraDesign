package desktop

import (
	"net"
	"path/filepath"
	"testing"
	"time"
	"lutradesign/internal/setup"
)

func TestSafeRead(t *testing.T) {
	for _, name := range []string{"lutradesign_template", "lutradesign_export", "lutradesign_connect", "lutradesign_release", "lutradesign_create", "lutradesign_unknown"} {
		if safeRead(name) {
			t.Fatal("unsafe retry", name)
		}
	}
	if !safeRead("lutradesign_selection") {
		t.Fatal("selection unavailable")
	}
}

func TestLeaseDrain(t *testing.T) {
	t.Setenv("LUTRADESIGN_IDLE_SECONDS", "")
	if idleTimeout() != 5*time.Minute {
		t.Fatal("incorrect default")
	}
	now := time.Now()
	l := leases{last: now}
	if l.retire(now.Add(299*time.Second), idleTimeout(), false) {
		t.Fatal("stopped early")
	}
	if !l.acquire() || !l.acquire() {
		t.Fatal("parallel callers denied")
	}
	if l.retire(now.Add(time.Hour), idleTimeout(), false) {
		t.Fatal("active work lost")
	}
	l.release()
	if l.retire(now, idleTimeout(), true) || l.acquire() {
		t.Fatal("accepting new work during upgrade")
	}
	l.release()
	if !l.retire(now, idleTimeout(), false) {
		t.Fatal("upgrade blocked")
	}
	sleep := leases{last: now}
	if !sleep.retire(now.Add(300*time.Second), idleTimeout(), false) || sleep.acquire() {
		t.Fatal("idle expiry lost")
	}
}
func TestServiceLock(t *testing.T) {
	p := setup.Paths{Codex: filepath.Join(t.TempDir(), "多人协作")}
	a, e := runLock(p, "service", false)
	if e != nil || a == nil {
		t.Fatal(e)
	}
	if !held(p, "service") {
		t.Fatal("missing service lock")
	}
	a.Close()
	if held(p, "service") {
		t.Fatal("orphaned service lock")
	}
	x, e := runLock(p, "gateway", true)
	if e != nil || x == nil {
		t.Fatal(e)
	}
	y, e := runLock(p, "gateway", true)
	if e != nil || y == nil {
		t.Fatal(e)
	}
	x.Close()
	if !held(p, "gateway") {
		t.Fatal("wrong gateway lifetime")
	}
	y.Close()
	if held(p, "gateway") {
		t.Fatal("gateway lock stuck")
	}
}
func TestPipeProof(t *testing.T) {
	for _, same := range []bool{true, false} {
		a, b := net.Pipe()
		server := peer{key: []byte("profile-a")}
		client := server
		if !same {
			client.key = []byte("profile-b")
		}
		done := make(chan error, 1)
		go func() { done <- server.authenticate(a, true) }()
		e := client.authenticate(b, false)
		if e != nil {
			b.Close()
		}
		result := <-done
		a.Close()
		b.Close()
		if (e == nil) != same || (result == nil) != same {
			t.Fatal(same, e, result)
		}
	}
}
