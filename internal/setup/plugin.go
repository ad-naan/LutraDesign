package setup

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"lutradesign/internal/bridge"
	"lutradesign/internal/figma"
)

func (p Paths) PluginDir() string { return filepath.Join(p.Codex, "lutradesign", "plugin") }
func (p Paths) Pair() (string, error) {
	data, err := os.ReadFile(filepath.Join(p.PluginDir(), ".pair"))
	if err != nil {
		return "", err
	}
	if _, e := hex.DecodeString(string(data)); len(data) != 48 || e != nil {
		return "", ErrConflict
	}
	return string(data), nil
}
func (p Paths) pluginChanges(remove, development bool) ([]change, error) {
	dir := p.PluginDir()
	secret, err := p.Pair()
	if os.IsNotExist(err) {
		secret = bridge.Key()
	} else if err != nil {
		return nil, err
	}
	index := filepath.Join(dir, ".managed")
	previous, err := read(index)
	if err != nil {
		return nil, err
	}
	checks := map[string]string{}
	if previous.exists && json.Unmarshal(previous.data, &checks) != nil {
		return nil, ErrConflict
	}
	files := figma.Files(secret)
	// Desktop resolves duplicate IDs to the first imported entry, even when
	// the user clicks the other manifest. Keep local fixtures isolated.
	if development {
		var manifest map[string]any
		if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil {
			return nil, err
		}
		manifest["name"] = "LutraDesign Lab (测试)"
		manifest["id"] = "1685930148221706403"
		files["manifest.json"], err = json.MarshalIndent(manifest, "", "  ")
		if err != nil {
			return nil, err
		}
	}
	files[".pair"] = []byte(secret)
	changes := []change{}
	hashes := map[string]string{}
	for _, name := range []string{".pair", "code.js", "ui.html", "manifest.json"} {
		path := filepath.Join(dir, name)
		old, err := read(path)
		if err != nil {
			return nil, err
		}
		if old.exists && checks[name] != hash(old.data) {
			return nil, ErrConflict
		}
		next := state{}
		if !remove {
			next = state{files[name], 0600, true}
			hashes[name] = hash(files[name])
		}
		changes = append(changes, change{path, old, next})
	}
	data, _ := json.Marshal(hashes)
	if remove {
		data = nil
	}
	return append(changes, change{index, previous, state{data, 0600, !remove}}), nil
}

// BuildPlugin is for test environments, separate from personal Codex settings.
func (p Paths) BuildPlugin() error {
	changes, err := p.pluginChanges(false, true)
	if err != nil {
		return err
	}
	return commitAll(nil, changes...)
}

// Verify the exact per-user generated artifacts, not just the plugin name
// or the mutable index. Never import a caller-supplied manifest.
func (p Paths) VerifyLocalPlugin() error {
	path, e := p.RegisteredCommand()
	if e != nil {
		return e
	}
	if e = p.VerifyRegistration(path); e != nil {
		return e
	}
	key, e := p.Pair()
	if e != nil {
		return e
	}
	for name, want := range figma.Files(key) {
		got, e := read(filepath.Join(p.PluginDir(), name))
		if e != nil || !got.exists || hash(got.data) != hash(want) {
			return ErrConflict
		}
	}
	return nil
}
