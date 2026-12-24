package design

import (
	"fmt"
	"strings"
)

// Create-only, in a separate local collection. Values are checked against every mode.
type Tokens struct {
	FileKey  string               `json:"fileKey"`
	Document string               `json:"document"`
	PageID   string               `json:"pageId"`
	Name     string               `json:"name" jsonschema:"New local collection. Existing collections are never modified."`
	Modes    []string             `json:"modes" jsonschema:"One to eight modes. Additional modes require file support."`
	Colors   map[string][]string  `json:"colors,omitempty" jsonschema:"Token names mapped to one #RRGGBB per mode in order."`
	Numbers  map[string][]float64 `json:"numbers,omitempty" jsonschema:"Token names mapped to one number per mode."`
}

func (t Tokens) Check() error {
	if !ValidKey(t.FileKey) || !nodePattern.MatchString(t.PageID) || strings.TrimSpace(t.Document) == "" || !validPart(t.Name) || len(t.Modes) < 1 || len(t.Modes) > 8 || len(t.Colors)+len(t.Numbers) < 1 || len(t.Colors)+len(t.Numbers) > 100 {
		return fmt.Errorf("请确认页面，提供新变量集合名称、1–8 个模式与 1–100 个变量")
	}
	modes := map[string]bool{}
	for _, m := range t.Modes {
		if !validPart(m) || modes[m] {
			return fmt.Errorf("模式无效或重复")
		}
		modes[m] = true
	}
	for k, values := range t.Colors {
		if !validPart(k) || len(values) != len(t.Modes) {
			return fmt.Errorf("请为每个模式提供颜色")
		}
		for _, v := range values {
			if !ValidColor(v) {
				return fmt.Errorf("请使用 #RRGGBB 颜色")
			}
		}
	}
	for k, values := range t.Numbers {
		if !validPart(k) || len(values) != len(t.Modes) || t.Colors[k] != nil {
			return fmt.Errorf("数值变量名称重复或模式不完整")
		}
		for _, v := range values {
			if v < -100000 || v > 100000 {
				return fmt.Errorf("变量数值过大")
			}
		}
	}
	return nil
}
