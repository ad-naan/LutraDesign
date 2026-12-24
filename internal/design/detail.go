package design

import (
	"fmt"
	"unicode/utf16"
)

type Run struct {
	Start      int     `json:"start" jsonschema:"Inclusive UTF-16 offset"`
	End        int     `json:"end" jsonschema:"Exclusive UTF-16 offset"`
	Family     string  `json:"family,omitempty"`
	Style      string  `json:"style,omitempty"`
	Size       float64 `json:"size,omitempty"`
	Fill       string  `json:"fill,omitempty"`
	Decoration string  `json:"decoration,omitempty" jsonschema:"UNDERLINE or STRIKETHROUGH"`
}
type Stop struct {
	Position float64  `json:"position"`
	Color    string   `json:"color"`
	Alpha    *float64 `json:"alpha,omitempty"`
}
type Gradient struct {
	Type  string `json:"type" jsonschema:"LINEAR RADIAL ANGULAR DIAMOND"`
	Stops []Stop `json:"stops" jsonschema:"2-16 sorted stops from 0 to 1"`
}

func (l Layer) detail() error {
	if len(l.Runs) > 0 {
		if l.Kind != "TEXT" || len(l.Runs) > 100 || l.TextStyleID != "" || l.PaintStyleID != "" || l.ColorVariable != "" || l.Gradient != nil || l.FillEnd != "" {
			return fmt.Errorf("局部文字样式需要独立的文字图层")
		}
		u := utf16.Encode([]rune(l.Text))
		valid := func(i int) bool { return i >= 0 && i <= len(u) && (i == len(u) || u[i] < 0xdc00 || u[i] > 0xdfff) }
		last := 0
		for _, r := range l.Runs {
			if r.Start < last || r.End <= r.Start || !valid(r.Start) || !valid(r.End) || r.Size < 0 || r.Size > 1000 || r.Size > 0 && r.Size < 1 || len(r.Family) > 120 || len(r.Style) > 100 || !one(r.Decoration, "", "UNDERLINE", "STRIKETHROUGH") || r.Fill != "" && !ValidColor(r.Fill) || r.Family+r.Style+r.Decoration+r.Fill == "" && r.Size == 0 {
				return fmt.Errorf("文字区间需按 UTF-16 顺序排列，不可重叠或截断字符")
			}
			last = r.End
		}
	}
	if g := l.Gradient; g != nil {
		if !one(g.Type, "LINEAR", "RADIAL", "ANGULAR", "DIAMOND") || len(g.Stops) < 2 || len(g.Stops) > 16 || l.Fill+l.FillEnd+l.ImageRef+l.PaintStyleID+l.ColorVariable != "" || l.Kind == "INSTANCE" {
			return fmt.Errorf("渐变需独立设置，支持 2–16 个色标")
		}
		last := -1.0
		for _, s := range g.Stops {
			if s.Position < 0 || s.Position > 1 || s.Position < last || !ValidColor(s.Color) || !between(s.Alpha, 0, 1) {
				return fmt.Errorf("渐变色标位置、透明度或颜色无效")
			}
			last = s.Position
		}
	}
	if !one(l.BlendMode, "", "NORMAL", "MULTIPLY", "SCREEN", "OVERLAY", "DARKEN", "LIGHTEN", "COLOR_BURN", "COLOR_DODGE", "SOFT_LIGHT", "HARD_LIGHT", "DIFFERENCE", "EXCLUSION", "HUE", "SATURATION", "COLOR", "LUMINOSITY") || !one(l.Mask, "", "ALPHA", "VECTOR", "LUMINANCE") || l.Mask != "" && l.Parent == "" {
		return fmt.Errorf("请检查混合模式与蒙版")
	}
	if len(l.Dashes) > 0 {
		if len(l.Dashes) > 16 || l.Stroke == "" {
			return fmt.Errorf("请指定虚线描边")
		}
		for _, v := range l.Dashes {
			if v <= 0 || v > 4096 {
				return fmt.Errorf("虚线长度无效")
			}
		}
	}
	if l.WindingRule != "" && (l.Kind != "VECTOR" || !one(l.WindingRule, "NONZERO", "EVENODD")) {
		return fmt.Errorf("请核对矢量填充规则")
	}
	if one(l.Kind, "STAR", "POLYGON") {
		if l.Points < 3 || l.Points > 100 {
			return fmt.Errorf("星形和多边形需要 3–100 个顶点")
		}
	} else if l.Points != 0 {
		return fmt.Errorf("只有星形和多边形可以设置顶点数")
	}
	return nil
}
