package service

import (
	"context"
	"encoding/json"
	"sync"
	"time"
	"lutradesign/internal/bridge"
)

type templateRequest struct {
	FileKey      string   `json:"fileKey"`
	Document     string   `json:"document"`
	PageID       string   `json:"pageId"`
	SelectionIDs []string `json:"selectionIds" jsonschema:"Current selection node ids in returned order. Empty list if none."`
	Name         string   `json:"name,omitempty" jsonschema:"Template name supplied by user. Prefer exact match."`
	NodeID       string   `json:"nodeId,omitempty" jsonschema:"Only a candidate explicitly confirmed by user or the already identified template in this file."`
	ListOnly     bool     `json:"listOnly,omitempty" jsonschema:"Inspect candidates without changing selection"`
	Offset       int      `json:"offset,omitempty" jsonschema:"For listOnly pagination"`
}

type SelectFile struct {
	FileKey string `json:"fileKey,omitempty" jsonschema:"Required when multiple plugins are active. Use fileKey from documents."`
}

func documents(ctx context.Context, h *bridge.Hub) any {
	keys := h.Sessions()
	items := make([]map[string]any, len(keys))
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	for i, key := range keys {
		wg.Add(1)
		go func() {
			defer wg.Done()
			item := map[string]any{"fileKey": key, "available": false}
			data, err := h.Call(ctx, key, "document", nil)
			if err == nil {
				var obj map[string]any
				if json.Unmarshal(data, &obj) == nil && obj != nil {
					for _, field := range []string{"document", "pageName", "pageId", "pluginVersion"} {
						item[field] = obj[field]
					}
					item["available"] = true
				}
			}
			items[i] = item
		}()
	}
	wg.Wait()
	return map[string]any{"items": items, "count": len(items)}
}
