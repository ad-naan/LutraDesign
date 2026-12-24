package setup

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func sandbox(t *testing.T) Paths {
	h := filepath.Join(t.TempDir(), "设计 Team 01")
	p := Paths{h, filepath.Join(h, ".codex")}
	if err := os.MkdirAll(p.Codex, 0700); err != nil {
		t.Fatal(err)
	}
	return p
}
func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func disk(t *testing.T, path string) []byte {
	t.Helper()
	d, e := os.ReadFile(path)
	must(t, e)
	return d
}
func TestLifecycle(t *testing.T) {
	p := sandbox(t)
	original := []byte("# keep me\r\n[mcp_servers.other]\r\ncommand = 'demo'")
	must(t, os.WriteFile(p.config(), original, 0600))
	must(t, p.Install([]byte("version1"), nil))
	first := disk(t, p.config())
	if !p.Installed() || !bytes.HasPrefix(first, original) {
		t.Fatal("not installed")
	}
	must(t, p.Install([]byte("version1"), nil))
	if !bytes.Equal(first, disk(t, p.config())) {
		t.Fatal("not idempotent")
	}
	must(t, p.Install([]byte("version2"), nil))
	if bytes.Equal(first, disk(t, p.config())) {
		t.Fatal("not upgraded")
	}
	must(t, p.Uninstall())
	if p.Installed() || !bytes.Equal(original, disk(t, p.config())) {
		t.Fatal("uninstall modified existing settings")
	}
	must(t, p.Uninstall())
}

func TestCurrentRegistration(t *testing.T) {
	p := sandbox(t)
	var current string
	must(t, p.Install([]byte("version1"), func(path string) error { current = path; return p.VerifyRegistration(path) }))
	must(t, p.VerifyRegistration(current))
	if p.VerifyRegistration(filepath.Join(p.Home, filepath.Base(current))) == nil {
		t.Fatal("unsafe executable path")
	}
	must(t, p.Install([]byte("version2"), nil))
	if p.VerifyRegistration(current) == nil {
		t.Fatal("old build accepted")
	}
}
func TestFreshInstallAndRepair(t *testing.T) {
	p := sandbox(t)
	must(t, p.Install([]byte("v1"), nil))
	must(t, os.Remove(p.skill()))
	must(t, p.Install([]byte("v1"), nil))
	if !ownedSkill(disk(t, p.skill())) {
		t.Fatal("missing skill")
	}
	must(t, p.Uninstall())
	if _, err := os.Stat(p.config()); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("left config")
	}
}
func TestConflicts(t *testing.T) {
	for _, initial := range []string{"[mcp_servers.lutradesign]\ncommand='other'", "invalid toml", serverConfig("one") + "\n" + serverConfig("two"), "[mcp_servers." + "bad"} {
		p := sandbox(t)
		must(t, os.WriteFile(p.config(), []byte(initial), 0600))
		if p.Install([]byte("v1"), nil) == nil || string(disk(t, p.config())) != initial {
			t.Fatal("conflict")
		}
		if _, e := os.Stat(p.skill()); !errors.Is(e, os.ErrNotExist) {
			t.Fatal("partial install")
		}
	}
}
func TestUserModifications(t *testing.T) {
	for _, target := range []string{"skill", "config"} {
		p := sandbox(t)
		must(t, p.Install([]byte("v1"), nil))
		path := p.skill()
		if target == "config" {
			path = p.config()
		}
		modified := bytes.Replace(disk(t, path), []byte("lutradesign"), []byte("another"), 1)
		must(t, os.WriteFile(path, modified, 0600))
		if p.Uninstall() == nil || !bytes.Equal(modified, disk(t, path)) {
			t.Fatal("user edits lost")
		}
	}
}
func TestRollback(t *testing.T) {
	p := sandbox(t)
	changes := []change{
		{p.skill(), state{}, state{[]byte("test"), 0600, true}},
		{p.config(), state{[]byte("stale"), 0600, true}, state{}},
	}
	if commitAll(nil, changes...) == nil {
		t.Fatal("expected conflict")
	}
	if _, err := os.Stat(p.skill()); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("failed rollback")
	}
}
func TestBadUpgradeRetainsPreviousVersion(t *testing.T) {
	p := sandbox(t)
	must(t, p.Install([]byte("stable"), nil))
	original := disk(t, p.config())
	err := p.Install([]byte("broken"), func(path string) error {
		if string(disk(t, path)) != "broken" {
			t.Fatal("wrong binary")
		}
		return errors.New("health check failed")
	})
	if err == nil || !bytes.Equal(original, disk(t, p.config())) || !p.Installed() {
		t.Fatal("no rollback")
	}
}
