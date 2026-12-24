package desktop

import (
	"context"
	"os"
	"testing"
	"time"
	"lutradesign/internal/bridge"
	"lutradesign/internal/figma"
	"lutradesign/internal/setup"
)

// Read-only opt-in desktop acceptance. Never send task data to the installer.
func TestInstalledGuidePairing(t *testing.T) {
	if os.Getenv("LUTRADESIGN_VERIFY_PAIRED_LOCAL") != "1" {
		t.Skip("requires paired LutraDesign Local")
	}
	p, e := setup.UserPaths()
	if e != nil {
		t.Fatal(e)
	}
	path, e := p.RegisteredCommand()
	if e != nil {
		t.Fatal(e)
	}
	if e = p.VerifyRegistration(path); e != nil {
		t.Fatal(e)
	}
	key, e := p.Pair()
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	last := ""
	e = watchRegistration(ctx, p.Codex, figma.Version, func() string { return bridge.DesktopState(key, path) }, func(s string) { last = s; t.Log("authenticated setup state", s) })
	if e != nil || last != "ready" {
		t.Fatal("pairing check", last, e)
	}
}
