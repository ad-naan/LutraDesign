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
	if action == "guided-setup" && mode == "mcp" {
		return standalone(action)
	}
	if !p.Installed() {
		return errors.New("未检测到安装。通用模式请双击 01；Codex 自动配置请双击包内的 .exe 或 .app。二选一即可。")
	}
	profile, repair := "通用模式", "重新运行 01"
	if mode == "serve" {
		profile, repair = "Codex 模式", "打开包内的 .exe 或 .app 修复 Codex 安装"
	}
	if _, err := p.Pair(); err != nil {
		return fmt.Errorf("插件配对文件异常，请%s，再运行 02 和 03", repair)
	}
	manifest := filepath.Join(p.PluginDir(), "manifest.json")
	for _, name := range []string{"manifest.json", "code.js", "ui.html"} {
		info, e := os.Stat(filepath.Join(p.PluginDir(), name))
		if e != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("插件缺少 %s，请%s，再运行 02 和 03", name, repair)
		}
	}
	if action == "guided-setup" {
		return printConfig(p, mode, true)
	}
	fmt.Println("当前安装：", profile)
	fmt.Println("Figma 插件清单：", manifest)
	if action == "plugin-folder" {
		fmt.Println("02  在 Figma 桌面版打开设计文件 → 插件 → 开发 → 从清单导入插件 → 选择上面的 manifest.json。")
		fmt.Println("已导入可跳过导入。运行 LutraDesign Local，保持插件窗口打开，再双击 03 检查连接。")
		fmt.Println("插件目录含本机配对数据，请勿转发。")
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
	fmt.Println("[1/3] 本地 MCP 服务正常。")
	if !status.Connected {
		hint := "在 Figma 桌面版打开设计文件，运行 LutraDesign Local 并保持窗口打开。首次导入请双击 02。"
		if status.State == "outdated" {
			hint = "请关闭旧版插件，双击 02 用当前清单重新导入并运行 LutraDesign Local。"
		}
		return fmt.Errorf("[2/3] Figma 插件未就绪。%s\n完成后再双击 03，客户端连接仍需在智能体中验证。", hint)
	}
	fmt.Printf("[2/3] Figma 插件已连接，文档数：%d。\n", status.DocumentCount)
	if status.DocumentCount > 1 {
		fmt.Println("有多个文档连接，请在智能体中指定目标文件，核对后再修改。")
	}
	fmt.Println("[3/3] 客户端待确认。请复制下面这句话发给智能体：")
	fmt.Println("用 LutraDesign 告诉我当前文件、页面和选区，先不修改。")
	fmt.Println("若找不到工具，请检查客户端配置并刷新工具列表。")
	return nil
}
