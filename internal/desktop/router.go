package desktop

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
	"lutradesign/internal/setup"
)

func Route(p setup.Paths, in io.Reader, out, diagnostics io.Writer) error {
	var path string
	var err error
	for i := 0; i < 60; i++ {
		path, err = p.RegisteredCommand()
		if !errors.Is(err, setup.ErrUpdating) {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		return err
	}
	if e := p.VerifyRegistration(path); e != nil {
		return e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "session")
	quiet(cmd)
	cmd.Stdin = in
	cmd.Stdout = out
	cmd.Stderr = diagnostics
	return cmd.Run()
}

func codexPath() string {
	if p, e := exec.LookPath("codex"); e == nil && filepath.IsAbs(p) {
		return p
	}
	if runtime.GOOS == "darwin" {
		home, _ := os.UserHomeDir()
		for _, base := range []string{"/Applications", filepath.Join(home, "Applications")} {
			p := filepath.Join(base, "Codex.app", "Contents", "Resources", "codex")
			if fi, e := os.Stat(p); e == nil && fi.Mode().IsRegular() && fi.Mode()&0111 != 0 {
				return p
			}
		}
	}
	return "codex"
}
