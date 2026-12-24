package desktop

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

// Check RPC compatibility on a throwaway, real Codex app-server. This is not
// evidence that the user's desktop exposes the daemon control socket.
func TestCodexReloadProtocol(t *testing.T) {
	if os.Getenv("LUTRADESIGN_TEST_CODEX") != "1" {
		t.Skip("requires local Codex")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CODEX_HOME", home)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "codex", "app-server", "-c", `openai_base_url="http://127.0.0.1:1/v1"`)
	cmd.Dir = home
	quiet(cmd)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	ok := refreshRPC(out, in)
	in.Close()
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("reload rejected")
	}
}
