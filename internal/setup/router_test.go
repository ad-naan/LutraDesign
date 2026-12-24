package setup

import (
	"bytes"
	"errors"
	"os"
	"testing"
)

func TestRouterLifecycle(t *testing.T) {
	p := sandbox(t)
	a := []byte("installer A")
	must(t, p.Install(a, nil))
	must(t, p.Install([]byte("installer B"), nil))
	path, e := p.RegisteredCommand()
	must(t, e)
	if !bytes.Equal(disk(t, p.Router()), a) || !bytes.Equal(disk(t, path), []byte("installer B")) {
		t.Fatal("router or registration changed incorrectly")
	}
	must(t, p.Uninstall())
	for _, file := range []string{p.Router(), p.Router() + ".sha256"} {
		if _, e := os.Stat(file); !errors.Is(e, os.ErrNotExist) {
			t.Fatal("router not removed")
		}
	}
	must(t, p.Install(a, nil))
	must(t, os.WriteFile(p.Router(), []byte("unmanaged"), 0700))
	if !errors.Is(p.Install(a, nil), ErrConflict) || !errors.Is(p.Uninstall(), ErrConflict) {
		t.Fatal("unmanaged router overwritten")
	}
}
