package service

import (
	"context"
	"errors"
	"time"
	"lutradesign/internal/bridge"
	"lutradesign/internal/launch"
	"lutradesign/internal/setup"
)

type ConnectRequest struct {
	Document string `json:"document,omitempty" jsonschema:"Optional exact expected name of the frontmost Figma design file. Never switches files."`
}

func matchDocument(list any, expected, version string) (string, error) {
	items := list.(map[string]any)["items"].([]map[string]any)
	key := ""
	for _, item := range items {
		if item["available"] != true || item["document"] != expected {
			continue
		}
		if item["pluginVersion"] != version {
			return "", errors.New("当前文件使用了旧版 LutraDesign 插件，请重新运行 LutraDesign Local")
		}
		if key != "" {
			return "", errors.New("已连接多个同名文件，请用 documents 和 selection 确认目标")
		}
		key, _ = item["fileKey"].(string)
	}
	return key, nil
}

func connect(ctx context.Context, h *bridge.Hub, home, version string, q ConnectRequest) (any, error) {
	if h == nil {
		return nil, errors.New("本机连接不可用，请先关闭闲置的 LutraDesign 会话")
	}
	p, err := setup.UserPaths()
	if err != nil || p.Codex != home {
		return nil, errors.New("无法确认当前安装目录")
	}
	opened, err := launch.Open(ctx, p, q.Document)
	if err != nil {
		return nil, err
	}
	deadline := time.NewTimer(12 * time.Second)
	defer deadline.Stop()
	for {
		key, e := matchDocument(documents(ctx, h), opened.Document, version)
		if e != nil {
			return nil, e
		}
		if key != "" {
			return map[string]any{"fileKey": key, "document": opened.Document, "pluginVersion": version, "action": opened.Action, "connected": true}, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-deadline.C:
			return nil, errors.New("未收到当前文件的配对响应。请确认 LutraDesign Local 没有暂停，或运行更新或修复")
		case <-time.After(350 * time.Millisecond):
		}
	}
}
