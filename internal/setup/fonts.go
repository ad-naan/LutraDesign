package setup

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"io/fs"
	"path/filepath"
	"strings"
)

//go:embed references/typography.md
var typography []byte

type face struct {
	Path, Name, PS, Family, Hash string
}
type installedFace struct {
	face
	file string
}

func (p Paths) fontChanges(remove bool) ([]change, func() error, error) {
	dir := filepath.Dir(p.skill())
	ref := filepath.Join(dir, "references", "typography.md")
	old, err := read(ref)
	if err != nil {
		return nil, nil, err
	}
	if old.exists && !ownedSkill(old.data) {
		return nil, nil, ErrConflict
	}
	var next state
	if !remove {
		next = state{[]byte(string(typography) + "\n<!-- LutraDesign " + hash(typography) + " -->\n"), 0600, true}
	}
	changes := []change{{ref, old, next}}
	if !remove && len(fontPack) == 0 {
		return changes, nil, nil
	}
	file := filepath.Join(dir, "assets", "fonts.zip")
	zipOld, err := read(file)
	if err != nil {
		return nil, nil, err
	}
	stamp, err := read(file + ".sha256")
	if err != nil {
		return nil, nil, err
	}
	if zipOld.exists && (!stamp.exists || string(stamp.data) != hash(zipOld.data)) {
		return nil, nil, ErrConflict
	}
	if !zipOld.exists && stamp.exists && len(stamp.data) != 64 {
		return nil, nil, ErrConflict
	}
	var archive, checksum state
	if !remove {
		archive = state{fontPack, 0600, true}
		checksum = state{[]byte(hash(fontPack)), 0600, true}
	}
	changes = append(changes, change{file, zipOld, archive}, change{file + ".sha256", stamp, checksum})
	// User fonts are shared by other apps and documents. Leave them on uninstall.
	if remove {
		return changes, nil, nil
	}
	folder, existing, err := userFonts(p.Home)
	if err != nil || folder == "" {
		return changes, nil, err
	}
	local, faces, err := stageFonts(fontPack, folder, existing)
	if err != nil {
		return nil, nil, err
	}
	return append(changes, local...), func() error { return registerFonts(faces) }, nil
}

var fontNormalizer = strings.NewReplacer(" ", "", "-", "", "_", "")

func fontKey(s string) string {
	return fontNormalizer.Replace(strings.ToLower(s))
}

// Only copy complete faces selected by the build. Never extract arbitrary ZIP paths.
func stageFonts(data []byte, folder string, existing map[string]bool) ([]change, []installedFace, error) {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, nil, err
	}
	index, err := fs.ReadFile(z, "activate.json")
	if err != nil {
		return nil, nil, err
	}
	var faces []face
	if json.Unmarshal(index, &faces) != nil || len(faces) == 0 {
		return nil, nil, ErrConflict
	}
	var changes []change
	var add []installedFace
	for _, f := range faces {
		ext := strings.ToLower(filepath.Ext(f.Path))
		if (ext != ".ttf" && ext != ".otf") || f.Name == "" || f.PS == "" {
			return nil, nil, ErrConflict
		}
		if existing[fontKey(f.PS)] || existing[fontKey(f.Name)] || existing[fontKey(filepath.Base(f.Path))] {
			continue
		}
		b, err := fs.ReadFile(z, f.Path)
		if err != nil || hash(b) != f.Hash {
			return nil, nil, ErrConflict
		}
		path := filepath.Join(folder, "LutraDesign-"+f.Hash[:24]+ext)
		prev, err := read(path)
		if err != nil {
			return nil, nil, err
		}
		if prev.exists && !bytes.Equal(prev.data, b) {
			return nil, nil, ErrConflict
		}
		if !prev.exists {
			changes = append(changes, change{path, prev, state{b, 0600, true}})
		}
		add = append(add, installedFace{f, path})
	}
	return changes, add, nil
}
