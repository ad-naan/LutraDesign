package launch

import (
	"context"
	_ "embed"
	"os/exec"
	"strings"
)

//go:embed menu.applescript
var menu string

func invoke(ctx context.Context, mode, manifest, expected string) (string, error) {
	out, err := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", menu, manifest, expected).Output()
	return strings.TrimSpace(string(out)), err
}
