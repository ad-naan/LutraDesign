package figma

import (
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportBoundaries(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "generated_images")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	valid := filepath.Join(root, "ok.png")
	outside := filepath.Join(dir, "outside.png")
	write := func(name string, width int) {
		f, e := os.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		m := image.NewRGBA(image.Rect(0, 0, width, 1))
		if filepath.Ext(name) == ".jpg" {
			e = jpeg.Encode(f, m, nil)
		} else {
			e = png.Encode(f, m)
		}
		if e != nil {
			t.Fatal(e)
		}
	}
	write(valid, 3)
	write(outside, 1)
	jpg := filepath.Join(root, "测试.jpg")
	write(jpg, 4)
	large := filepath.Join(root, "large.png")
	write(large, 4097)
	bad := filepath.Join(root, "bad.png")
	data, err := os.ReadFile(valid)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(bad, data[:len(data)-8], 0600); err != nil {
		t.Fatal(err)
	}
	q := ImageImport{FileKey: strings.Repeat("a", 32), Document: "Mock", PageID: "0:1"}
	for _, p := range []string{valid, jpg} {
		q.Path = p
		r, e := Image(q, root)
		if e != nil {
			t.Fatal(e)
		}
		m := r.Data.(map[string]any)
		if len(m["imageRef"].(string)) != 64 || m["path"] != nil {
			t.Fatal(m)
		}
	}
	blocked := []string{bad, large, outside, root, "ok.png", root + string(os.PathSeparator) + ".." + string(os.PathSeparator) + "outside.png"}
	link := filepath.Join(root, "link.png")
	if os.Symlink(outside, link) == nil {
		blocked = append(blocked, link)
	}
	for _, p := range blocked {
		q.Path = p
		if _, e := Image(q, root); e == nil {
			t.Fatalf("accepted %s", p)
		}
	}
}
