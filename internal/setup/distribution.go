package setup

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const teamIndex = "LutraDesign.team.json"
const teamRules = "Team.lutradesign.json"
const macBinary = "LutraDesign.app/Contents/MacOS/LutraDesign"
const winBinary = "LutraDesign-Windows-x64.exe"

var kitFiles = []string{winBinary, macBinary, "LutraDesign.app/Contents/Info.plist", "THIRD_PARTY_NOTICES.txt", "先读我.txt",
	"01-安装智能体连接器.cmd",
	"02-打开Figma插件目录.cmd",
	"03-检查连接.cmd",
	"01-安装智能体连接器.command",
	"02-打开Figma插件目录.command",
	"03-检查连接.command",
}

type kit struct {
	Runtime string            `json:"runtime"`
	Files   map[string]string `json:"files"`
}

var ErrKit = errors.New("团队安装包不完整或已被修改，请完整解压后再安装")

func indexData(data []byte, version string) (kit, error) {
	var k kit
	if strict(data, &k) != nil || k.Runtime != version || len(k.Files) != len(kitFiles) {
		return k, ErrKit
	}
	for _, name := range kitFiles {
		if len(k.Files[name]) != 64 {
			return k, ErrKit
		}
	}
	return k, nil
}
func (p Paths) kitDir(version string) string {
	return filepath.Join(p.Codex, "lutradesign", "distribution", version)
}
func (p Paths) hasKit(version string) bool {
	st, e := os.Lstat(filepath.Join(p.kitDir(version), teamIndex))
	return e == nil && st.Mode().IsRegular()
}

// Cache only the original, unpaired release artifacts. No SDK, project tree or
// credentials are needed when a designer reissues a kit on the other platform.
func (p Paths) kitChanges(exe, version string, binary []byte) ([]change, error) {
	dir := filepath.Dir(exe)
	native := winBinary
	if runtime.GOOS == "darwin" {
		dir = filepath.Clean(filepath.Join(dir, "..", "..", ".."))
		native = macBinary
	}
	idx, e := read(filepath.Join(dir, teamIndex))
	if e != nil {
		return nil, e
	}
	if !idx.exists {
		return nil, nil
	}
	k, e := indexData(idx.data, version)
	if e != nil || k.Files[native] != hash(binary) {
		return nil, ErrKit
	}
	incoming, e := readEdition(filepath.Join(dir, teamRules))
	if e != nil {
		return nil, ErrKit
	}
	b, prev, e := p.book()
	if e != nil {
		return nil, e
	}
	var changes []change
	// A new program with no team edits should not erase existing rules.
	if len(incoming.Parents) > 0 {
		if e = b.adopt(incoming); e != nil {
			return nil, e
		}
		changes = append(changes, p.saveBook(b, prev))
	}
	src, e := os.OpenRoot(dir)
	if e != nil {
		return nil, e
	}
	defer src.Close()
	for _, name := range append([]string{teamIndex}, kitFiles...) {
		var data []byte
		switch name {
		case teamIndex:
			data = idx.data
		case native:
			data = binary
		default:
			info, err := src.Lstat(name)
			if err != nil || !info.Mode().IsRegular() || info.Size() > 350<<20 {
				return nil, ErrKit
			}
			data, err = src.ReadFile(name)
			if err != nil || hash(data) != k.Files[name] {
				return nil, ErrKit
			}
		}
		path := filepath.Join(p.kitDir(version), filepath.FromSlash(name))
		old, e := read(path)
		if e != nil {
			return nil, e
		}
		if old.exists && hash(old.data) != hash(data) {
			return nil, ErrKit
		}
		if !old.exists {
			changes = append(changes, change{path, old, state{data, 0600, true}})
		}
	}
	return changes, nil
}

func writeKit(dst, base, version string, book []byte) error {
	src, err := os.OpenRoot(base)
	if err != nil {
		return ErrKit
	}
	defer src.Close()
	index, err := src.ReadFile(teamIndex)
	if err != nil {
		return ErrKit
	}
	k, err := indexData(index, version)
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer out.Close()
	w := zip.NewWriter(out)
	for _, name := range append([]string{teamIndex, teamRules}, kitFiles...) {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		h.SetMode(0644)
		if name == winBinary || name == macBinary || strings.HasSuffix(name, ".command") {
			h.SetMode(0755)
		}
		entry, e := w.CreateHeader(h)
		if e != nil {
			return e
		}
		switch name {
		case teamIndex:
			_, e = entry.Write(index)
		case teamRules:
			_, e = entry.Write(book)
		default:
			file, openErr := src.Open(name)
			if openErr != nil {
				return ErrKit
			}
			digest := sha256.New()
			_, e = io.Copy(io.MultiWriter(entry, digest), file)
			file.Close()
			if fmt.Sprintf("%x", digest.Sum(nil)) != k.Files[name] {
				return ErrKit
			}
		}
		if e != nil {
			return e
		}
	}
	if err = w.Close(); err != nil {
		return err
	}
	if err = out.Sync(); err != nil {
		return err
	}
	return out.Close()
}

func equalFile(a, b string) bool {
	sum := func(path string) string {
		st, e := os.Lstat(path)
		if e != nil || !st.Mode().IsRegular() {
			return ""
		}
		f, e := os.Open(path)
		if e != nil {
			return ""
		}
		defer f.Close()
		h := sha256.New()
		if _, e = io.Copy(h, f); e != nil {
			return ""
		}
		return fmt.Sprintf("%x", h.Sum(nil))
	}
	x := sum(a)
	return x != "" && x == sum(b)
}

// Read one bounded data member without extracting any executable or following archive paths.
func readZipRules(path string) ([]byte, error) {
	z, e := zip.OpenReader(path)
	if e != nil {
		return nil, ErrRules
	}
	defer z.Close()
	if len(z.File) > 32 {
		return nil, ErrRules
	}
	var match *zip.File
	for _, item := range z.File {
		if item.Name != teamRules {
			continue
		}
		if match != nil || item.UncompressedSize64 > 1<<20 || !item.Mode().IsRegular() {
			return nil, ErrRules
		}
		match = item
	}
	if match == nil {
		return nil, ErrRules
	}
	f, e := match.Open()
	if e != nil {
		return nil, e
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, 1<<20+1))
}
func writeZipRules(path string, data []byte) error {
	out, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer out.Close()
	w := zip.NewWriter(out)
	member, e := w.Create(teamRules)
	if e != nil {
		return e
	}
	if _, e = member.Write(data); e != nil {
		return e
	}
	if e = w.Close(); e != nil {
		return e
	}
	if e = out.Sync(); e != nil {
		return e
	}
	return out.Close()
}

func (p Paths) stageRelease(version, folder string, r edition) (ruleResult, func() error, func(), error) {
	var result ruleResult
	if version == "" || strings.ContainsAny(version, "/\\:") || version == "." || version == ".." {
		return result, nil, nil, ErrKit
	}
	dir := filepath.Join(folder, "Releases")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return result, nil, nil, err
	}
	tmp, err := os.MkdirTemp(dir, ".publishing-")
	if err != nil {
		return result, nil, nil, err
	}
	cleanup := func() { _ = os.RemoveAll(tmp) }
	name := fmt.Sprintf("LutraDesign-%s-R%d-%s", version, len(r.Parents), r.Digest[:10])
	dest := filepath.Join(dir, name)
	data, _ := json.MarshalIndent(r, "", "  ")
	update := name + "-Rules.zip"
	result.Update = filepath.Join(dest, update)
	names := []string{update}
	if err = writeZipRules(filepath.Join(tmp, update), data); err != nil {
		cleanup()
		return result, nil, nil, err
	}
	if p.hasKit(version) {
		filename := name + "-Team.zip"
		if err = writeKit(filepath.Join(tmp, filename), p.kitDir(version), version, data); err != nil {
			cleanup()
			return result, nil, nil, err
		}
		names = append(names, filename)
		result.Installer = filepath.Join(dest, filename)
	}
	finish := func() error {
		if st, e := os.Lstat(dest); e == nil {
			if !st.IsDir() {
				return ErrConflict
			}
			for _, name := range names {
				if !equalFile(filepath.Join(tmp, name), filepath.Join(dest, name)) {
					return ErrConflict
				}
			}
			return nil
		} else if !os.IsNotExist(e) {
			return e
		}
		return os.Rename(tmp, dest)
	}
	return result, finish, cleanup, nil
}
