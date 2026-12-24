package main

import (
	"os"
	"path/filepath"
	"testing"

	"lutradesign/internal/setup"
)

// Exercise the same install, verify and remove code as the desktop UI.
func TestPackagedSetup(t *testing.T) {
	path := os.Getenv("LUTRADESIGN_BIN")
	if path == "" {
		t.Skip("use the preview binary built by scripts/package.py")
	}
	binary, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(t.TempDir(), "示例用户 Designer")
	p := setup.Paths{Home: home, Codex: filepath.Join(home, ".codex")}
	t.Setenv("CODEX_HOME", p.Codex)
	if err = p.Install(binary, probe); err != nil {
		t.Fatal(err)
	}
	if !p.Installed() {
		t.Fatal("not registered")
	}
	if err = p.Install(binary, probe); err != nil {
		t.Fatal(err)
	}
	if err = p.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if p.Installed() {
		t.Fatal("still registered")
	}
}
