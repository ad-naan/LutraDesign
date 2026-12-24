package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"lutradesign/internal/desktop"
	"lutradesign/internal/setup"
)

func serverConfig(p setup.Paths, mode string) map[string]any {
	return map[string]any{"command": p.Router(), "args": []string{mode}}
}

func manageLocal(p setup.Paths) {
	switch localChoice("已安装通用 MCP，无需另装 Codex 版。", "查看配置", "更新或修复") {
	case 1:
		showLocal(p)
	case 2:
		installLocal(p)
	}
}

func installLocal(p setup.Paths) {
	if err := os.Setenv("CODEX_HOME", p.Codex); err != nil {
		notify("无法设置通用模式目录，请检查用户目录权限。")
		return
	}
	if _, err := install(p, false); err != nil {
		notify("通用 MCP 安装未完成：" + err.Error())
		return
	}
	showLocal(p)
}

func guideConfig(p setup.Paths, mode string) string {
	server := serverConfig(p, mode)
	if mode == "serve" && os.Getenv("CODEX_HOME") != "" {
		server["env"] = map[string]string{"CODEX_HOME": p.Codex}
	}
	data, _ := json.MarshalIndent(map[string]any{"mcpServers": map[string]any{"lutradesign": server}}, "", "  ")
	return string(data)
}

func showLocal(p setup.Paths) {
	config := guideConfig(p, "mcp")
	if _, err := desktop.Guide(p, version, config, false); err == nil {
		return
	}
	// Keep the native clipboard flow if the desktop window cannot be launched.
	text := "通用 MCP 已安装，客户端连接待确认。\n\n在智能体客户端添加本地服务：\n类型：stdio\n名称：lutradesign\n程序：" + p.Router() + "\n参数：mcp\n\n使用 JSON 时只合并 mcpServers.lutradesign，保留其他服务。"
	choice := localChoice(text, "复制 JSON", "复制程序路径")
	if choice == 0 {
		return
	}
	data := []byte(p.Router())
	if choice == 1 {
		data = []byte(config)
	}
	cmd := exec.Command("/usr/bin/pbcopy")
	if runtime.GOOS == "windows" {
		cmd = exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference='Stop'; [Console]::InputEncoding=[Text.Encoding]::UTF8; Set-Clipboard -Value ([Console]::In.ReadToEnd())`)
	} else {
		cmd.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8")
	}
	cmd.Stdin = bytes.NewReader(data)
	if err := cmd.Run(); err != nil {
		notify("复制失败。请运行 01 查看并手动复制配置。")
		return
	}
	notify("已复制。请在客户端保存配置并刷新工具列表。\n\n02  在 Figma 桌面版打开设计文件，从开发菜单导入以下清单，运行 LutraDesign Local 并保持窗口打开：\n" + filepath.Join(p.PluginDir(), "manifest.json") + "\n\n03  双击「检查连接」，再让智能体核对当前文件、页面和选区，先不修改。")
}
