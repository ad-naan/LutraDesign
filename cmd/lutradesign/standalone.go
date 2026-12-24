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
	case "mcp-setup", "portable-setup":
		if _, err = install(p, false); err != nil {
			return err
		}
		if action == "mcp-setup" {
			fmt.Fprintln(os.Stderr, "Figma:", filepath.Join(p.PluginDir(), "manifest.json"))
			fmt.Fprintln(os.Stderr, "Skill:", filepath.Join(p.Codex, "skills", "lutradesign", "SKILL.md"))
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(map[string]any{"mcpServers": map[string]any{
			"lutradesign": map[string]any{"command": p.Router(), "args": []string{"mcp"}},
		}})
	default:
		if !p.Installed() {
			return fmt.Errorf("请先运行 LutraDesign 的 mcp-setup 子命令")
		}
		return desktop.RunGateway(context.Background(), p, version)
	}
}
