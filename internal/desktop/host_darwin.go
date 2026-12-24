package desktop

import (
	"context"
	"os/exec"
	"time"
)

func quiet(*exec.Cmd) {}

// Launch in the background without quitting an existing application.
func reopen() error {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "/usr/bin/open", "-g", "-b", "com.openai.codex").Run()
}
