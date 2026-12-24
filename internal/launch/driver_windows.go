package launch

import (
	"context"
	_ "embed"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

//go:embed windows.ps1
var adapter string

func native(ctx context.Context, mode, expected string) (string, error) {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-STA", "-Command", adapter)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "WD_LOCAL_PHASE="+mode, "WD_LOCAL_TARGET="+expected)
	raw, err := cmd.Output()
	if err != nil {
		if x, ok := err.(*exec.ExitError); ok {
			return strings.TrimSpace(string(x.Stderr)), err
		}
	}
	return strings.TrimSpace(string(raw)), err
}
func invoke(ctx context.Context, mode, manifest, expected string) (string, error) {
	value, err := native(ctx, mode, expected)
	if err != nil || !strings.HasPrefix(value, "picker ") {
		return value, err
	}
	header, doc, ok := strings.Cut(value, "|")
	var h uintptr
	var pid uint32
	if _, e := fmt.Sscanf(header, "picker %d %d", &h, &pid); e != nil || !ok || doc == "" || expected != "" && doc != expected {
		return "mismatch", nil
	}
	for i := 0; i < 14; i++ {
		f, e := dialogFields(h, pid)
		if e == nil && f.edit != 0 && f.open != 0 && f.cancel != 0 {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err := fillManifest(h, pid, manifest, true); err != nil {
		return "import", nil
	}
	for i := 0; i < 25 && dialogOK(h, pid); i++ {
		time.Sleep(120 * time.Millisecond)
	}
	if dialogOK(h, pid) {
		return "import", nil
	}
	time.Sleep(1200 * time.Millisecond)
	value, err = native(ctx, "run", doc)
	if err == nil && (value == "started|"+doc || value == "running|"+doc) {
		return "imported|" + doc, nil
	}
	return value, err
}
