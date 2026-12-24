package design

import (
	"fmt"
	"regexp"
	"strings"
)

type Compound struct {
	Key       string   `json:"key"`
	Name      string   `json:"name"`
	Operation string   `json:"operation" jsonschema:"UNION, SUBTRACT, INTERSECT, EXCLUDE or FLATTEN. Operands ordered bottom to top."`
	Inputs    []string `json:"inputs" jsonschema:"Sibling shape keys in a free layout frame, or earlier compound keys."`
	Fill      string   `json:"fill,omitempty"`
}
type Link struct {
	Key           string `json:"key" jsonschema:"Source layer key in the new frame"`
	Trigger       string `json:"trigger" jsonschema:"ON_CLICK ON_HOVER ON_PRESS ON_DRAG AFTER_TIMEOUT MOUSE_ENTER MOUSE_LEAVE MOUSE_UP MOUSE_DOWN"`
	DelayMS       int    `json:"delayMs,omitempty" jsonschema:"Wait in milliseconds for mouse events or AFTER_TIMEOUT"`
	Direction     string `json:"direction,omitempty" jsonschema:"LEFT RIGHT TOP or BOTTOM for directional transitions only"`
	Easing        string `json:"easing,omitempty" jsonschema:"LINEAR EASE_IN EASE_OUT or EASE_IN_AND_OUT"`
	Action        string `json:"action" jsonschema:"NAVIGATE, OVERLAY, SWAP, BACK or CLOSE"`
	DestinationID string `json:"destinationId,omitempty" jsonschema:"Current page selected or session-created top-level frame ID. Omit for BACK and CLOSE."`
	Transition    string `json:"transition,omitempty" jsonschema:"DISSOLVE SMART_ANIMATE MOVE_IN MOVE_OUT PUSH SLIDE_IN SLIDE_OUT. Omit for instant."`
	Milliseconds  int    `json:"milliseconds,omitempty"`
}

func (s Scene) validateExtras(known map[string]Layer) error {
	if len(s.Compounds) > 80 || len(s.Links) > 64 {
		return fmt.Errorf("请拆分布尔运算或交互")
	}
	used := map[string]bool{}
	for _, c := range s.Compounds {
		_, exists := known[c.Key]
		if exists || !layerKey.MatchString(c.Key) || strings.TrimSpace(c.Name) == "" || len(c.Name) > 240 || !one(c.Operation, "UNION", "SUBTRACT", "INTERSECT", "EXCLUDE", "FLATTEN") || len(c.Inputs) < 1 || len(c.Inputs) > 64 || len(c.Inputs) == 1 && c.Operation != "FLATTEN" || c.Fill != "" && !ValidColor(c.Fill) {
			return fmt.Errorf("请检查布尔运算、图层名称和形状数量")
		}
		parent := ""
		for _, id := range c.Inputs {
			l, ok := known[id]
			if !ok || used[id] || l.Mask != "" || !one(l.Kind, "RECTANGLE", "ELLIPSE", "VECTOR", "COMPOUND", "STAR", "POLYGON") || known[l.Parent].Layout != "" || parent != "" && parent != l.Parent {
				return fmt.Errorf("布尔运算需要同一自由布局容器中未使用的形状")
			}
			parent = l.Parent
			used[id] = true
		}
		known[c.Key] = Layer{Kind: "COMPOUND", Parent: parent}
	}
	triggers := map[string]bool{}
	for _, link := range s.Links {
		_, ok := known[link.Key]
		k := link.Key + "." + link.Trigger
		if !ok || used[link.Key] || triggers[k] || !one(link.Trigger, "ON_CLICK", "ON_HOVER", "ON_PRESS", "ON_DRAG", "AFTER_TIMEOUT", "MOUSE_ENTER", "MOUSE_LEAVE", "MOUSE_UP", "MOUSE_DOWN") || !one(link.Action, "NAVIGATE", "OVERLAY", "SWAP", "CLOSE", "BACK") {
			return fmt.Errorf("交互图层或触发条件无效")
		}
		triggers[k] = true
		if link.DelayMS < 0 || link.DelayMS > 60000 || link.Trigger == "AFTER_TIMEOUT" && link.DelayMS == 0 || strings.HasPrefix(link.Trigger, "ON_") && link.DelayMS != 0 {
			return fmt.Errorf("请核对触发延迟")
		}
		directional := one(link.Transition, "MOVE_IN", "MOVE_OUT", "PUSH", "SLIDE_IN", "SLIDE_OUT")
		if directional && !one(link.Direction, "LEFT", "RIGHT", "TOP", "BOTTOM") || !directional && link.Direction != "" || link.Transition == "" && link.Easing != "" || !one(link.Easing, "", "EASE_IN", "EASE_OUT", "EASE_IN_AND_OUT", "LINEAR") {
			return fmt.Errorf("动画方向或缓动方式无效")
		}
		if one(link.Action, "BACK", "CLOSE") {
			if link.DestinationID != "" || link.Transition != "" || link.Milliseconds != 0 {
				return fmt.Errorf("返回和关闭无需目标或动画")
			}
		} else if !nodePattern.MatchString(link.DestinationID) || !directional && !one(link.Transition, "", "SMART_ANIMATE", "DISSOLVE") || link.Milliseconds < 0 || link.Milliseconds > 5000 || (link.Milliseconds == 0) != (link.Transition == "") {
			return fmt.Errorf("请检查交互目标和动画时间")
		}
	}
	return nil
}

type EditJob struct {
	Source    Source            `json:"source"`
	Edits     []Patch           `json:"edits"`
	Revisions map[string]string `json:"revisions" jsonschema:"Map each edited node id to its revision from a fresh audit"`
	InPlace   bool              `json:"inPlace" jsonschema:"Only true if user requested changes to this specific original, or testing a newly created frame"`
}

var revisionPattern = regexp.MustCompile("^[a-f0-9]{16}$")

func PlanEdit(j EditJob) (map[string]any, error) {
	if !j.InPlace || len(j.Edits) == 0 || len(j.Revisions) != len(j.Edits) {
		return nil, fmt.Errorf("直接编辑需要明确指定原稿和每层的检查版本")
	}
	for _, e := range j.Edits {
		if !revisionPattern.MatchString(j.Revisions[e.ID]) || e.Variants != nil {
			return nil, fmt.Errorf("请核对图层版本，实例状态请在副本中切换")
		}
	}
	plan, err := PlanCopies(Batch{Source: j.Source, Outputs: []Output{{Label: "原稿", Edits: j.Edits}}})
	if err != nil {
		return nil, err
	}
	return map[string]any{"target": plan.Target, "name": plan.Name, "pageId": plan.PageID, "outputs": plan.Outputs, "revisions": j.Revisions}, nil
}
