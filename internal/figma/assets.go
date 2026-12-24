package figma

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"lutradesign/internal/design"
)

type ImageImport struct {
	FileKey  string `json:"fileKey"`
	Document string `json:"document"`
	PageID   string `json:"pageId"`
	Path     string `json:"path" jsonschema:"Absolute path of local PNG or JPEG inside generated_images or Downloads/LutraDesign"`
}

// Only the plugin receives image bytes. Never relay a path or filesystem error.
func Image(q ImageImport, roots ...string) (Request, error) {
	if !design.ValidKey(q.FileKey) || strings.TrimSpace(q.Document) == "" || q.PageID == "" || !filepath.IsAbs(q.Path) {
		return Request{}, fmt.Errorf("请检查当前文件、页面和图片路径")
	}
	for _, dir := range roots {
		rel, e := filepath.Rel(dir, q.Path)
		if e != nil || !filepath.IsLocal(rel) {
			continue
		}
		root, e := os.OpenRoot(dir)
		if e != nil {
			break
		}
		defer root.Close()
		st, e := root.Stat(rel)
		const limit = 12 << 20
		if e != nil || !st.Mode().IsRegular() || st.Size() > limit {
			break
		}
		f, e := root.Open(rel)
		if e != nil {
			break
		}
		defer f.Close()
		data, e := io.ReadAll(io.LimitReader(f, limit+1))
		if e != nil || len(data) > limit {
			break
		}
		cfg, format, e := image.DecodeConfig(bytes.NewReader(data))
		if e != nil || (format != "png" && format != "jpeg") || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 {
			break
		}
		if _, _, e = image.Decode(bytes.NewReader(data)); e != nil {
			break
		}
		return Request{q.FileKey, map[string]any{"document": q.Document, "pageId": q.PageID, "imageRef": fmt.Sprintf("%x", sha256.Sum256(data)), "data": data}}, nil
	}
	return Request{}, fmt.Errorf("请使用 generated_images 目录或下载目录 LutraDesign 内的有效 PNG 或 JPEG，单边最多 4096 像素，文件不超过 12 MiB")
}
