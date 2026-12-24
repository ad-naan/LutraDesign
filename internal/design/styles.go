package design

import (
	"fmt"
	"strings"
)

type Styles struct {
	Source Source      `json:"source"`
	Items  []StyleSpec `json:"items" jsonschema:"Create new named local styles from audited layers, without modifying the source."`
}
type StyleSpec struct {
	ID   string `json:"id"`
	Kind string `json:"kind" jsonschema:"PAINT, TEXT, EFFECT or GRID"`
	Name string `json:"name"`
}

func PlanStyles(s Styles) (Target, error) {
	t, e := ParseTarget(s.Source.URL)
	if e != nil {
		return t, e
	}
	if len(s.Items) < 1 || len(s.Items) > 40 || !nodePattern.MatchString(s.Source.PageID) || strings.TrimSpace(s.Source.Name) == "" {
		return t, fmt.Errorf("请核对画板，单次支持 1–40 个样式")
	}
	seen := map[string]bool{}
	for _, item := range s.Items {
		k := item.Kind + "/" + item.Name
		if !nodePattern.MatchString(item.ID) || !one(item.Kind, "TEXT", "PAINT", "EFFECT", "GRID") || !validPart(item.Name) || seen[k] {
			return t, fmt.Errorf("请核对图层、类型和样式名称")
		}
		seen[k] = true
	}
	return t, nil
}
func (l Layer) validateBindings() error {
	if l.Kind == "INSTANCE" && (l.PaintStyleID != "" || l.TextStyleID != "" || l.EffectStyleID != "" || l.GridStyleID != "" || len(l.NumberVariables) > 0) {
		return fmt.Errorf("实例沿用主组件绑定")
	}
	if l.PaintStyleID != "" && (l.ImageRef != "" || l.ColorVariable != "" || l.FillEnd != "") || l.TextStyleID != "" && l.Kind != "TEXT" || l.EffectStyleID != "" && (l.Shadow != nil || l.Blur != 0) || l.GridStyleID != "" && l.Kind != "FRAME" {
		return fmt.Errorf("请检查样式类型，样式不能与同类覆盖同时设置")
	}
	for _, id := range []string{l.PaintStyleID, l.TextStyleID, l.EffectStyleID, l.GridStyleID} {
		if len(id) > 240 {
			return fmt.Errorf("样式 ID 无效")
		}
	}
	for prop, id := range l.NumberVariables {
		if !strings.HasPrefix(id, "VariableID:") || len(id) > 160 || !one(prop, "width", "height", "opacity", "itemSpacing", "paddingLeft", "paddingRight", "paddingTop", "paddingBottom", "topLeftRadius", "topRightRadius", "bottomLeftRadius", "bottomRightRadius", "strokeWeight") {
			return fmt.Errorf("数值变量或绑定属性无效")
		}
		if (strings.HasPrefix(prop, "padding") || prop == "itemSpacing") && l.Layout == "" {
			return fmt.Errorf("间距变量需要自动布局")
		}
	}
	return nil
}
