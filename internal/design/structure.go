package design

import (
	"fmt"
	"strings"
)

type Structure struct {
	Action   string   `json:"action" jsonschema:"move, duplicate, remove, group, ungroup, lock. Only changes the new copy."`
	IDs      []string `json:"ids" jsonschema:"Original layer IDs. For group, provide at least two siblings. Otherwise exactly one."`
	ParentID string   `json:"parentId,omitempty" jsonschema:"Destination frame for move. Uses local coordinates."`
	Index    *int     `json:"index,omitempty" jsonschema:"Zero-based destination index for move. Omit to append."`
	Name     string   `json:"name,omitempty" jsonschema:"Required for group and duplicate."`
}

func checkStructure(ops []Structure) error {
	if len(ops) > 64 {
		return fmt.Errorf("请分批调整图层")
	}
	for _, op := range ops {
		if !one(op.Action, "move", "duplicate", "remove", "group", "ungroup", "lock") || op.Action == "group" && (len(op.IDs) < 2 || len(op.IDs) > 100) || op.Action != "group" && len(op.IDs) != 1 {
			return fmt.Errorf("请检查图层操作和数量")
		}
		if op.Action == "move" {
			if !nodePattern.MatchString(op.ParentID) || op.Index != nil && (*op.Index < 0 || *op.Index >= 3000) {
				return fmt.Errorf("请指定移动目标和有效层级")
			}
		} else if op.ParentID != "" || op.Index != nil {
			return fmt.Errorf("仅移动操作可指定目标容器")
		}
		if len(op.Name) > 240 || one(op.Action, "group", "duplicate") != (strings.TrimSpace(op.Name) != "") {
			return fmt.Errorf("仅编组和复制需要名称")
		}
		seen := map[string]bool{}
		for _, id := range op.IDs {
			if !nodePattern.MatchString(id) || seen[id] || id == op.ParentID {
				return fmt.Errorf("图层编号无效、重复或循环")
			}
			seen[id] = true
		}
	}
	return nil
}
