package design

import (
	"fmt"
	"regexp"
	"strings"
)

var keyPattern = regexp.MustCompile("^[0-9a-f]{32}$")

func ValidKey(k string) bool   { return keyPattern.MatchString(k) }
func ValidColor(v string) bool { return color.MatchString(v) }

type Asset struct {
	URL  string `json:"url"`
	Name string `json:"name"`
}
type ExportRequest struct {
	Assets  []Asset  `json:"assets"`
	Formats []string `json:"formats,omitempty" jsonschema:"Only user-requested png, jpg, svg, pdf. Default png."`
	Scale   float64  `json:"scale,omitempty" jsonschema:"Only if requested. Raster export multiplier."`
}
type Download struct {
	FileKey       string  `json:"fileKey"`
	NodeID        string  `json:"nodeId"`
	DefaultFormat string  `json:"defaultFormat,omitempty"`
	DefaultScale  float64 `json:"defaultScale,omitempty"`
}
type Delivery struct {
	Stem string   `json:"stem"`
	Args Download `json:"arguments"`
}
type Manifest struct {
	Tool  string     `json:"tool"`
	Tasks []Delivery `json:"tasks"`
}

var unsafeName = regexp.MustCompile(`[[:cntrl:]<>:"/\\|?*]`)
var reserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[0-9]|lpt[0-9])(\.|$)`)

func Exports(q ExportRequest) (Manifest, error) {
	if len(q.Assets) == 0 || len(q.Assets) > 100 || q.Scale < 0 || q.Scale > 10 {
		return Manifest{}, fmt.Errorf("每批最多 100 个素材，请核对倍率")
	}
	seen := map[string]bool{}
	for _, f := range q.Formats {
		if !map[string]bool{"png": true, "jpg": true, "pdf": true, "svg": true}[f] || seen[f] {
			return Manifest{}, fmt.Errorf("导出格式不支持或重复")
		}
		seen[f] = true
	}
	if len(q.Formats) == 0 {
		q.Formats = []string{""}
	}
	r := Manifest{Tool: "export"}
	names := map[string]bool{}
	for _, a := range q.Assets {
		t, e := ParseTarget(a.URL)
		if e != nil {
			return Manifest{}, e
		}
		base := strings.Trim(unsafeName.ReplaceAllString(a.Name, "_"), ". ")
		if base == "" || reserved.MatchString(base) {
			base = "asset_" + strings.ReplaceAll(t.NodeID, ":", "-")
		}
		if len(base) > 150 {
			base = strings.ToValidUTF8(base[:150], "")
		}
		name := base
		for i := 2; names[strings.ToLower(name)]; i++ {
			name = fmt.Sprintf("%s-%d", base, i)
		}
		names[strings.ToLower(name)] = true
		for _, f := range q.Formats {
			d := Download{FileKey: t.FileKey, NodeID: t.NodeID, DefaultFormat: f}
			if f != "pdf" && f != "svg" {
				d.DefaultScale = q.Scale
			}
			r.Tasks = append(r.Tasks, Delivery{name, d})
		}
	}
	return r, nil
}
