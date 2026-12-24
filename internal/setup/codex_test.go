package setup

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Integration test against an installed Codex CLI, with a disposable home.
// Never read or update the current user's Codex configuration.
func TestCodexConfig(t *testing.T) {
	if os.Getenv("LUTRADESIGN_TEST_CODEX") != "1" {
		t.Skip("opt in with LUTRADESIGN_TEST_CODEX=1")
	}
	codex, err := exec.LookPath("codex")
	must(t, err)
	p := sandbox(t)
	t.Setenv("CODEX_HOME", p.Codex)
	t.Setenv("HOME", p.Home)
	t.Setenv("USERPROFILE", p.Home)
	must(t, p.Install([]byte("test binary"), nil))
	cmd := exec.Command(codex, "mcp", "get", "lutradesign", "--json")
	cmd.Dir = p.Home
	out, err := cmd.Output()
	if err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			t.Log(string(e.Stderr))
		}
		t.Fatal(err)
	}
	var config struct {
		Enabled   bool `json:"enabled"`
		Transport struct {
			Command string            `json:"command"`
			Env     map[string]string `json:"env"`
			Args    []string          `json:"args"`
		} `json:"transport"`
	}
	must(t, json.Unmarshal(out, &config))
	if !config.Enabled || filepath.Dir(config.Transport.Command) != p.bin() || config.Transport.Env["CODEX_HOME"] != p.Codex || len(config.Transport.Args) != 1 || config.Transport.Args[0] != "serve" {
		t.Fatalf("unexpected config %s", out)
	}
	must(t, p.Uninstall())
}
