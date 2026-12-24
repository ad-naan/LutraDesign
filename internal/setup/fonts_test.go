package setup

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFontAssetSafety(t *testing.T) {
	var data bytes.Buffer
	w := zip.NewWriter(&data)
	faceData := []byte("font content")
	a := face{Path: "team/test.ttf", Name: "Test Face", PS: "Test-Regular", Hash: hash(faceData)}
	manifest, e := json.Marshal([]face{a})
	must(t, e)
	for name, b := range map[string][]byte{a.Path: faceData, "activate.json": manifest, "team/extra.ttf": faceData} {
		entry, e := w.Create(name)
		must(t, e)
		_, e = entry.Write(b)
		must(t, e)
	}
	must(t, w.Close())
	folder := t.TempDir()
	changes, fonts, e := stageFonts(data.Bytes(), folder, map[string]bool{fontKey("test FACE"): true})
	must(t, e)
	if len(changes)+len(fonts) != 0 {
		t.Fatal("existing face not skipped")
	}
	changes, fonts, e = stageFonts(data.Bytes(), folder, nil)
	must(t, e)
	if len(changes) != 1 || len(fonts) != 1 || filepath.Dir(changes[0].path) != folder {
		t.Fatal("unexpected font destination")
	}
	must(t, commitAll(nil, changes...))
	again, _, e := stageFonts(data.Bytes(), folder, nil)
	must(t, e)
	if len(again) != 0 {
		t.Fatal("identical file rewritten")
	}
	must(t, os.WriteFile(changes[0].path, []byte("changed"), 0600))
	if _, _, e = stageFonts(data.Bytes(), folder, nil); !errors.Is(e, ErrConflict) {
		t.Fatal("modified file accepted")
	}
}
func TestFontReferenceLifecycle(t *testing.T) {
	p := sandbox(t)
	path := filepath.Join(filepath.Dir(p.skill()), "references", "typography.md")
	must(t, p.Install([]byte("1"), nil))
	if !ownedSkill(disk(t, path)) {
		t.Fatal("missing reference")
	}
	must(t, p.Uninstall())
	if _, e := os.Stat(path); !errors.Is(e, os.ErrNotExist) {
		t.Fatal(e)
	}
	must(t, os.WriteFile(path, []byte("team edits"), 0600))
	if e := p.Install([]byte("2"), nil); !errors.Is(e, ErrConflict) {
		t.Fatal("team edits overwritten")
	}
}
