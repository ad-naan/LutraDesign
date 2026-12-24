package desktop

import (
	"strings"
	"lutradesign/internal/design"
)

// The compatibility client must select the same file as the requested tool.
func (q sessionInput) target() string {
	if key, ok := q.Arguments["fileKey"].(string); ok {
		return key
	}
	args := q.Arguments
	if s, ok := args["source"].(map[string]any); ok {
		args = s
	}
	if assets, ok := args["assets"].([]any); ok && len(assets) > 0 {
		if first, ok := assets[0].(map[string]any); ok {
			args = first
		}
	}
	if url, ok := args["url"].(string); ok && strings.HasPrefix(url, "wd://") {
		if t, e := design.ParseTarget(url); e == nil {
			return t.FileKey
		}
	}
	return ""
}
