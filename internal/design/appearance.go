package design

import (
	"fmt"
	"regexp"
	"strings"
)

type Shadow struct {
	Color  string  `json:"color"`
	Alpha  float64 `json:"alpha"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Blur   float64 `json:"blur"`
	Spread float64 `json:"spread,omitempty"`
	Inner  bool    `json:"inner,omitempty"`
}

// Vector path data only, never SVG documents, URLs, attributes or scripts.
var pathData = regexp.MustCompile("^[Mm][MmLlHhVvCcSsQqTtAaZz0-9.,+ eE\\t\\r\\n-]+$")

func (l Layer) appearance() error {
	if l.Kind == "VECTOR" {
		if len(l.Path) > 32000 || !pathData.MatchString(l.Path) {
			return fmt.Errorf("请提供有效的矢量路径数据")
		}
	} else if l.Path != "" {
		return fmt.Errorf("仅矢量图层支持路径")
	}
	if l.Rotation < -180 || l.Rotation > 180 || l.Blur < 0 || l.Blur > 500 {
		return fmt.Errorf("请检查旋转角度和模糊半径")
	}
	if s := l.Shadow; s != nil {
		if !ValidColor(s.Color) || s.Alpha <= 0 || s.Alpha > 1 || s.X < -2000 || s.X > 2000 || s.Y < -2000 || s.Y > 2000 || s.Spread < -500 || s.Spread > 500 || s.Blur < 0 || s.Blur > 500 {
			return fmt.Errorf("阴影参数无效")
		}
	}
	if l.Kind == "INSTANCE" && (l.Shadow != nil || l.Blur != 0) {
		return fmt.Errorf("实例沿用主组件效果")
	}
	for _, v := range []string{l.Horizontal, l.Vertical} {
		if !one(v, "", "MIN", "CENTER", "MAX", "STRETCH", "SCALE", "FILL") {
			return fmt.Errorf("布局约束无效")
		}
	}
	return nil
}
func validVariants(m map[string]string) bool {
	if len(m) == 0 || len(m) > 8 {
		return false
	}
	for k, v := range m {
		if !validPart(k) || !validPart(v) || one(strings.ToLower(k), "constructor", "prototype", "__proto__") {
			return false
		}
	}
	return true
}
