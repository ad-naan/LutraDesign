package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"lutradesign/internal/setup"
)

// Prefer an existing installation. The two profiles use different pairing data.
func portable(action string) error {
	codex, err := setup.UserPaths()
	if err != nil {
		return err
	}
	local := setup.Paths{Home: codex.Home, Codex: filepath.Join(codex.Home, ".lutradesign")}
	p, mode := local, "mcp"
	if codex.Codex != local.Codex && codex.Installed() {
		if local.Installed() {
			return errors.New("检测到两套安装，请先按说明卸载不使用的模式，避免插件配对冲突")
		}
		p, mode = codex, "serve"
	}
	if action == "portable-setup" {
		if mode == "serve" {
			return fmt.Errorf("已检测到 Codex 版，未重复安装。请共用程序 %s，参数 serve", p.Router())
		}
		return standalone(action)
	}
	if !p.Installed() {
		return errors.New("未检测到安装，请先运行 01 安装智能体连接器")
	}
	if _, err := p.Pair(); err != nil {
		return errors.New("插件配对文件异常，请使用原安装模式修复")
	}
	manifest := filepath.Join(p.PluginDir(), "manifest.json")
	for _, name := range []string{"manifest.json", "code.js", "ui.html"} {
		info, e := os.Stat(filepath.Join(p.PluginDir(), name))
		if e != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("插件缺少 %s，请使用原安装模式修复", name)
		}
	}
	fmt.Println("Figma 插件清单：", manifest)
	if action == "plugin-folder" {
		fmt.Println("Figma 桌面版 → 打开设计文件 → 插件 → 开发 → 从清单导入插件。选择 manifest.json，运行 LutraDesign Local 并保持窗口打开。")
		switch runtime.GOOS {
		case "windows":
			return exec.Command("explorer.exe", "/select,", manifest).Start()
		case "darwin":
			return exec.Command("open", "-R", manifest).Run()
		}
		return nil
	}
	return checkConnection(p.Router(), mode)
}

func checkConnection(path, mode string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "lutradesign-check", Version: version}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: exec.CommandContext(ctx, path, mode)}, nil)
	if err != nil {
		return fmt.Errorf("MCP 握手失败：%w", err)
	}
	defer session.Close()
	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "lutradesign_status", Arguments: map[string]any{}})
	if err != nil {
		return fmt.Errorf("读取连接状态失败：%w", err)
	}
	var status struct {
		Listening, Connected bool
		State                string
		DocumentCount        int
	}
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil || res.IsError || json.Unmarshal(raw, &status) != nil || !status.Listening {
		return errors.New("本地 MCP 服务未就绪，请检查端口占用或修复安装")
	}
	fmt.Println("本地 MCP 服务正常。此检查不验证智能体客户端注册。")
	if !status.Connected {
		return fmt.Errorf("Figma 插件未就绪（%s）。请打开设计文件，运行 LutraDesign Local；首次导入请使用 02", status.State)
	}
	fmt.Printf("Figma 插件已连接，文档数：%d。请让智能体核对当前页面和选区。\n", status.DocumentCount)
	return nil
}
