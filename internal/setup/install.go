package setup

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Paths struct{ Home, Codex string }

func UserPaths() (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, err
	}
	codex := os.Getenv("CODEX_HOME")
	if codex == "" {
		codex = filepath.Join(home, ".codex")
	}
	if !filepath.IsAbs(codex) || !filepath.IsAbs(home) {
		return Paths{}, ErrConfig
	}
	return Paths{home, codex}, nil
}
func (p Paths) config() string { return filepath.Join(p.Codex, "config.toml") }
func (p Paths) skill() string {
	if p.Codex == filepath.Join(p.Home, ".lutradesign") {
		return filepath.Join(p.Codex, "skills", "lutradesign", "SKILL.md")
	}
	return filepath.Join(p.Home, ".agents", "skills", "lutradesign", "SKILL.md")
}
func (p Paths) bin() string { return filepath.Join(p.Codex, "lutradesign", "bin") }
func (p Paths) Installed() bool {
	if _, err := os.Lstat(p.skill()); err == nil {
		return true
	}
	cfg, err := read(p.config())
	return err == nil && bytes.Contains(cfg.data, []byte(begin))
}

type state struct {
	data   []byte
	mode   os.FileMode
	exists bool
}

func read(path string) (state, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return state{}, nil
	}
	if err != nil {
		return state{}, err
	}
	if !info.Mode().IsRegular() {
		return state{}, ErrConflict
	}
	b, err := os.ReadFile(path)
	return state{b, info.Mode().Perm(), true}, err
}

type change struct {
	path     string
	from, to state
}

func (c change) commit() error {
	if c.from.exists == c.to.exists && (c.from.mode == c.to.mode || runtime.GOOS == "windows") && bytes.Equal(c.from.data, c.to.data) {
		return nil
	}
	current, err := read(c.path)
	if err != nil {
		return err
	}
	if current.exists != c.from.exists || !bytes.Equal(current.data, c.from.data) {
		return ErrConflict
	}
	if !c.to.exists {
		return os.Remove(c.path)
	}
	dir := filepath.Dir(c.path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".lutradesign-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(c.to.data); err == nil {
		err = file.Chmod(c.to.mode)
	}
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), c.path)
}
func commitAll(verify func() error, changes ...change) error {
	rollback := func(n int, cause error) error {
		for j := n - 1; j >= 0; j-- {
			v := changes[j]
			cause = errors.Join(cause, change{v.path, v.to, v.from}.commit())
		}
		return cause
	}
	for i, c := range changes {
		if err := c.commit(); err != nil {
			return rollback(i, err)
		}
	}
	if verify != nil {
		if err := verify(); err != nil {
			return rollback(len(changes), err)
		}
	}
	return nil
}

func (p Paths) Uninstall() error {
	return p.apply(nil, true, nil, "", "")
}

// Install verifies the exact executable registered in Codex before removing any previous version.
func (p Paths) Install(binary []byte, check func(string) error) error {
	return p.apply(binary, false, check, "", "")
}

// Write a hash-named executable to avoid replacing a running Windows process.
func (p Paths) InstallFrom(binary []byte, check func(string) error, exe, version string) error {
	return p.apply(binary, false, check, exe, version)
}

func (p Paths) apply(binary []byte, uninstall bool, check func(string) error, exe, version string) error {
	if !uninstall && len(binary) == 0 {
		return ErrConflict
	}
	if err := os.MkdirAll(p.Codex, 0700); err != nil {
		return err
	}
	lock := filepath.Join(p.Codex, "lutradesign.install.lock")
	f, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	f.Close()
	defer os.Remove(lock)
	cfg, err := read(p.config())
	if err != nil {
		return err
	}
	oldSkill, err := read(p.skill())
	if err != nil {
		return err
	}
	if oldSkill.exists && !ownedSkill(oldSkill.data) {
		return ErrConflict
	}
	changes, err := p.pluginChanges(uninstall, false)
	if err != nil {
		return err
	}
	router, err := p.routerChanges(binary, uninstall)
	if err != nil {
		return err
	}
	changes = append(changes, router...)
	path := ""
	var nextSkill state
	if !uninstall {
		path = filepath.Join(p.bin(), hash(binary))
		if runtime.GOOS == "windows" {
			path += ".exe"
		}
		old, err := read(path)
		if err != nil {
			return err
		}
		if old.exists && !bytes.Equal(old.data, binary) {
			return ErrConflict
		}
		changes = append(changes, change{path, old, state{binary, 0700, true}})
		nextSkill = state{sealedSkill(), 0600, true}
	}
	updated, err := configure(cfg.data, path, uninstall)
	if err != nil {
		return err
	}
	cfgMode := cfg.mode
	if !cfg.exists {
		cfgMode = 0600
	}
	nextCfg := state{updated, cfgMode, cfg.exists || !uninstall}
	if uninstall && len(updated) == 0 && len(cfg.data) > 0 {
		nextCfg = state{}
	}
	changes = append(changes, change{p.skill(), oldSkill, nextSkill}, change{p.config(), cfg, nextCfg})
	resources, enable, err := p.fontChanges(uninstall)
	if err != nil {
		return err
	}
	guide, e := p.rulesGuideChange(uninstall)
	if e != nil {
		return e
	}
	changes = append(changes, guide)
	changes = append(changes, resources...)
	if exe != "" {
		kit, err := p.kitChanges(exe, version, binary)
		if err != nil {
			return err
		}
		changes = append(changes, kit...)
	}
	verify := func() error {
		if check != nil {
			if err := check(path); err != nil {
				return err
			}
		}
		if enable != nil {
			return enable()
		}
		return nil
	}
	if err = commitAll(verify, changes...); err != nil {
		return err
	}
	// Old, in-use versions can remain locked until the next run.
	entries, _ := os.ReadDir(p.bin())
	for _, entry := range entries {
		file := filepath.Join(p.bin(), entry.Name())
		if path == file || !entry.Type().IsRegular() || len(strings.TrimSuffix(entry.Name(), ".exe")) != 64 {
			continue
		}
		if s, e := read(file); e == nil && hash(s.data) == strings.TrimSuffix(entry.Name(), ".exe") {
			_ = os.Remove(file)
		}
	}
	return nil
}
