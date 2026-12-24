//go:build !windows && !darwin

package desktop

import (
	"errors"
	"os/exec"
)

func quiet(*exec.Cmd) {}
func reopen() error   { return errors.New("unsupported desktop") }
