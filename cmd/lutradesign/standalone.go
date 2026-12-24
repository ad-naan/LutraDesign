package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"lutradesign/internal/desktop"
	"lutradesign/internal/setup"
)

// Reuse the verified registry and daemon in a private profile. The override
// only affects this process and its children, never the calling MCP host.
func standalone(action string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if err := os.Setenv("CODEX_HOME", filepath.Join(home, ".lutradesign")); err != nil {
		return err
	}
	p, err := setup.UserPaths()
	if err != nil {
		return err
	}
	switch action {
	case "mcp-remove":
		return p.Uninstall()
	case "mcp-setup", "portable-setup", "guided-setup":
		if _, err = install(p, false); err != nil {
			return err
		}
		if action == "mcp-setup" {
			fmt.Fprintln(os.Stderr, "Figma:", filepath.Join(p.PluginDir(), "manifest.json"))
			fmt.Fprintln(os.Stderr, "Skill:", filepath.Join(p.Codex, "skills", "lutradesign", "SKILL.md"))
		}
		return printConfig(p, "mcp", action == "guided-setup")
	default:
		if !p.Installed() {
			return fmt.Errorf("请先运行 LutraDesign 的 mcp-setup 子命令")
		}
		return desktop.RunGateway(context.Background(), p, version)
	}
}

// Keep the scripting commands JSON-only. The distribution shortcuts use guided output.
func printConfig(p setup.Paths, mode string, guided bool) error {
	server := serverConfig(p, mode)
	if guided {
		if mode == "serve" {
			fmt.Println("01  已沿用 Codex 安装，无需重复安装。只用 Codex 可直接前往 02。")
			if os.Getenv("CODEX_HOME") != "" {
				server["env"] = map[string]string{"CODEX_HOME": p.Codex}
				fmt.Println("表单环境变量 CODEX_HOME：", p.Codex)
			}
		} else {
			fmt.Println("01  通用模式已安装。还需在智能体客户端添加连接。")
		}
		fmt.Println("以下两种配置方式任选一种：")
		fmt.Println("填表：类型 stdio，名称 lutradesign")
		fmt.Println("程序：", p.Router())
		fmt.Println("参数：", mode)
		fmt.Println("或用 JSON：合并下方的 mcpServers.lutradesign，保留其他服务。")
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(map[string]any{"mcpServers": map[string]any{"lutradesign": server}}); err != nil {
		return err
	}
	if guided {
		fmt.Println("保存后刷新客户端工具列表。")
		fmt.Println("下一步：双击 02 导入并运行 Figma 插件。插件已运行？直接双击 03 检查连接。")
	}
	return nil
}
