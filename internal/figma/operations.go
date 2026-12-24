package figma

import (
	_ "embed"
	"fmt"
	"strings"

	"lutradesign/internal/design"
)

//go:embed structure.js
var structure string

//go:embed workspace.js
var workspace string

//go:embed copies.js
var copies string

//go:embed audit.js
var audit string

//go:embed library.js
var library string

func Copies(b design.Batch) (Request, error) {
	plan, e := design.PlanCopies(b)
	if e != nil {
		return Request{}, e
	}
	return Request{plan.Target.FileKey, plan}, nil
}
func Table(t design.Table) (Request, error) {
	b, e := design.FromTable(t)
	if e != nil {
		return Request{}, e
	}
	return Copies(b)
}

type AuditRequest struct {
	URL         string   `json:"url"`
	Offset      int      `json:"offset,omitempty"`
	Limit       int      `json:"limit,omitempty"`
	Palette     []string `json:"palette,omitempty" jsonschema:"Optional approved hex colors #RRGGBB"`
	Fonts       []string `json:"fonts,omitempty"`
	MinFontSize int      `json:"minFontSize,omitempty"`
}

func paging(offset int, limit *int) error {
	if *limit == 0 {
		*limit = 20
	}
	if offset < 0 || offset > 100000 || *limit < 1 || *limit > 50 {
		return fmt.Errorf("每页支持 1–50 项，请核对分页参数")
	}
	return nil
}
func Audit(q AuditRequest) (Request, error) {
	t, e := design.ParseTarget(q.URL)
	if e != nil {
		return Request{}, e
	}
	if e = paging(q.Offset, &q.Limit); e != nil {
		return Request{}, e
	}
	if q.MinFontSize < 0 {
		return Request{}, fmt.Errorf("最小字号无效")
	}
	palette := []string{}
	for _, v := range q.Palette {
		if !design.ValidColor(v) {
			return Request{}, fmt.Errorf("需提供 #RRGGBB 颜色")
		}
		palette = append(palette, strings.ToUpper(v))
	}
	return Request{t.FileKey, map[string]any{"target": t, "fonts": append([]string{}, q.Fonts...), "palette": palette, "limit": q.Limit, "offset": q.Offset, "minFontSize": q.MinFontSize}}, nil
}

type LibraryRequest struct {
	FileKey      string `json:"fileKey"`
	Kind         string `json:"kind" jsonschema:"One of pages, components, collections, variables, fonts, text, paint, effect, grid"`
	PageID       string `json:"pageId,omitempty"`
	CollectionID string `json:"collectionId,omitempty"`
	Offset       int    `json:"offset,omitempty"`
	Limit        int    `json:"limit,omitempty"`
}

func Library(q LibraryRequest) (Request, error) {
	if !design.ValidKey(q.FileKey) {
		return Request{}, fmt.Errorf("请提供已确认的设计文件编号")
	}
	if e := paging(q.Offset, &q.Limit); e != nil {
		return Request{}, e
	}
	switch q.Kind {
	case "pages", "fonts", "collections", "text", "paint", "effect", "grid":
	case "components":
		if q.PageID == "" {
			return Request{}, fmt.Errorf("请先定位组件所在页")
		}
	case "variables":
		if q.CollectionID == "" {
			return Request{}, fmt.Errorf("请先定位变量集合")
		}
	default:
		return Request{}, fmt.Errorf("不支持的清单类型")
	}
	// Offset zero is optional in the MCP schema but required for slicing in the plugin.
	return Request{q.FileKey, map[string]any{"kind": q.Kind, "pageId": q.PageID,
		"collectionId": q.CollectionID, "offset": q.Offset, "limit": q.Limit}}, nil
}
