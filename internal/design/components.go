package design

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type ComponentJob struct {
	Interactions []Interaction   `json:"interactions,omitempty" jsonschema:"Optional native change-to reactions between variants. Item indices start at 1."`
	FileKey      string          `json:"fileKey"`
	Document     string          `json:"document"`
	PageID       string          `json:"pageId"`
	Name         string          `json:"name"`
	Columns      int             `json:"columns,omitempty"`
	Items        []ComponentItem `json:"items" jsonschema:"One source makes a component. Multiple sources make a native variant set with matching property keys and unique values."`
}
type ComponentItem struct {
	URL        string            `json:"url" jsonschema:"Top-level frame URL from selection, create or variants"`
	Properties map[string]string `json:"properties,omitempty" jsonschema:"Variant axes and values, e.g. Size and State. No commas or equals signs."`
}
type Interaction struct {
	From         int    `json:"from"`
	To           int    `json:"to"`
	Trigger      string `json:"trigger" jsonschema:"ON_CLICK, ON_HOVER, ON_PRESS or ON_DRAG"`
	Milliseconds int    `json:"milliseconds,omitempty" jsonschema:"0 for instant, otherwise Smart Animate duration, up to 5000 ms"`
}
type componentSource struct {
	NodeID     string            `json:"nodeId"`
	Name       string            `json:"name"`
	Properties map[string]string `json:"properties,omitempty"`
}

func validPart(s string) bool {
	return s != "" && len(s) <= 100 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, ",=\n\r\x00")
}
func PlanComponents(j ComponentJob) (map[string]any, error) {
	if !ValidKey(j.FileKey) || !nodePattern.MatchString(j.PageID) || strings.TrimSpace(j.Document) == "" || strings.TrimSpace(j.Name) == "" || len(j.Name) > 240 || len(j.Items) < 1 || len(j.Items) > 24 || j.Columns < 0 || j.Columns > 24 {
		return nil, fmt.Errorf("请确认文件、页面和组件名，每组支持 1–24 份画板")
	}
	if j.Columns == 0 {
		j.Columns = min(4, len(j.Items))
	}
	var sources []componentSource
	used := map[string]bool{}
	axes := []string{}
	for k := range j.Items[0].Properties {
		if !validPart(k) || k == "__proto__" || k == "constructor" || k == "prototype" {
			return nil, fmt.Errorf("变体属性名无效")
		}
		axes = append(axes, k)
	}
	sort.Strings(axes)
	if (len(j.Items) > 1) != (len(axes) > 0) || len(axes) > 8 {
		return nil, fmt.Errorf("单组件请省略变体属性，多组件请提供 1–8 个维度")
	}
	for _, item := range j.Items {
		t, err := ParseTarget(item.URL)
		if err != nil || t.FileKey != j.FileKey || len(item.Properties) != len(axes) {
			return nil, fmt.Errorf("来源会话或变体维度不一致")
		}
		names := []string{}
		for _, k := range axes {
			v := item.Properties[k]
			if !validPart(v) {
				return nil, fmt.Errorf("请提供有效的 %s 变体值", k)
			}
			names = append(names, k+"="+v)
		}
		name := strings.Join(names, ", ")
		if name == "" {
			name = j.Name
		}
		if used[name] || len(name) > 500 {
			return nil, fmt.Errorf("变体组合重复或名称过长")
		}
		used[name] = true
		sources = append(sources, componentSource{t.NodeID, name, item.Properties})
	}
	seed := []any{"components-v1", j.PageID, j.Name, j.Columns, sources}
	if len(j.Interactions) > 0 {
		usedTriggers := map[string]bool{}
		for _, link := range j.Interactions {
			k := fmt.Sprint(link.From, link.Trigger)
			if link.From < 1 || link.To < 1 || link.From > len(sources) || link.To > len(sources) || link.From == link.To || usedTriggers[k] || !one(link.Trigger, "ON_CLICK", "ON_PRESS", "ON_HOVER", "ON_DRAG") || link.Milliseconds < 0 || link.Milliseconds > 5000 {
				return nil, fmt.Errorf("变体交互的起点、目标、触发方式或时长无效")
			}
			usedTriggers[k] = true
		}
		seed = append(seed, j.Interactions)
	}
	raw, _ := json.Marshal(seed)
	sum := sha256.Sum256(raw)
	return map[string]any{"document": j.Document, "pageId": j.PageID, "name": j.Name, "columns": j.Columns, "items": sources, "interactions": j.Interactions, "key": fmt.Sprintf("%x", sum[:12])}, nil
}
