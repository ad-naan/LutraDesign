package setup

import (
	"bytes"
	"path/filepath"
	"runtime"
)

// Keep a stable entry point even when a conversation has cached old tools.
// The checked, content-addressed executable handles the actual request.
func (p Paths) Router() string {
	name := "current"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(p.Codex, "lutradesign", name)
}
func (p Paths) routerChanges(binary []byte, remove bool) ([]change, error) {
	path := p.Router()
	old, e := read(path)
	if e != nil {
		return nil, e
	}
	stamp, e := read(path + ".sha256")
	if e != nil {
		return nil, e
	}
	if old.exists && (!stamp.exists || !bytes.Equal(stamp.data, []byte(hash(old.data)))) {
		return nil, ErrConflict
	}
	if !remove && old.exists {
		return nil, nil
	}
	var program, proof state
	if !remove {
		program = state{binary, 0700, true}
		proof = state{[]byte(hash(binary)), 0600, true}
	}
	return []change{{path, old, program}, {path + ".sha256", stamp, proof}}, nil
}
