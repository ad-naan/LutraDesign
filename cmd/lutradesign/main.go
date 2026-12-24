package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"lutradesign/internal/bridge"
	"lutradesign/internal/desktop"
	"lutradesign/internal/figma"
	"lutradesign/internal/service"
	"lutradesign/internal/setup"
)

var version = figma.Version

const activationNotice = "自动连接 Codex，保留正在进行的对话，并尝试在当前 Figma 文件里启动 LutraDesign Local。"
const welcome = "选择连接方式\n\n通用 MCP（推荐）：支持本地 stdio 的智能体均可使用。安装后手动添加服务，无需 Codex。\n\nCodex 自动配置：仅在使用 Codex 时选择。将写入 Codex 配置，并尝试启动 Figma 插件。"
const firstUse = "\n\n在 Figma 桌面版打开设计文件，选择插件 → 开发 → 从清单导入插件。随后运行 LutraDesign Local。\n\n"

func probe(path string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "lutradesign-setup", Version: version}, nil)
	// Test the new executable on its own loopback port while the old version
	// is still running. Production activation is verified separately.
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: exec.CommandContext(ctx, path, "self-test")}, nil)
	if err != nil {
		return err
	}
	defer session.Close()
	r, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "lutradesign_status", Arguments: map[string]any{}})
	if err != nil {
		return err
	}
	var status struct{ Listening bool }
	raw, err := json.Marshal(r.StructuredContent)
	if err != nil || r.IsError || json.Unmarshal(raw, &status) != nil || !status.Listening {
		return errors.New("本机服务自检失败")
	}
	return nil
}

func install(paths setup.Paths, activate bool) (desktop.Result, error) {
	file, err := os.Executable()
	if err != nil {
		return desktop.Unavailable, err
	}
	binary, err := os.ReadFile(file)
	if err != nil {
		return desktop.Unavailable, err
	}
	var installed string
	err = paths.InstallFrom(binary, func(path string) error {
		installed = path
		return probe(path)
	}, file, version)
	if err != nil || !activate {
		return desktop.Pending, err
	}
	return desktop.Activate(paths.Codex, func() bool {
		return desktop.GatewayReady(paths, installed)
	}), nil
}

func activationMessage(r desktop.Result) string {
	switch r {
	case desktop.Ready:
		return "LutraDesign 已在 Codex 中运行。"
	case desktop.Pending:
		return "配置已保存，在 Codex 中说「用 LutraDesign 检查连接」即可。"
	default:
		return "配置已保存，请确认已安装并打开 Codex。"
	}
}

func main() {
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-psn_") {
		switch os.Args[1] {
		case "guided-setup", "portable-setup", "plugin-folder", "connection-check":
			if err := portable(os.Args[1]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		case "mcp-setup", "mcp", "mcp-remove":
			if err := standalone(os.Args[1]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		case "route", "check":
			p, err := setup.UserPaths()
			var in io.Reader = os.Stdin
			if os.Args[1] == "check" {
				in = strings.NewReader(`{"tool":"lutradesign_check"}`)
			}
			if err == nil {
				err = desktop.Route(p, in, os.Stdout, os.Stderr)
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		case "session":
			p, err := setup.UserPaths()
			if err == nil {
				var path string
				path, err = os.Executable()
				if err == nil {
					err = p.VerifyRegistration(path)
				}
			}
			if err == nil {
				err = desktop.Session(p.Codex, version, os.Stdin, os.Stdout)
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		case "install":
			paths, err := setup.UserPaths()
			activate := len(os.Args) == 3 && os.Args[2] == "--activate"
			if len(os.Args) > 2 && !activate {
				os.Exit(2)
			}
			var state desktop.Result
			if err == nil {
				state, err = install(paths, activate)
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("LutraDesign", version, filepath.Join(paths.PluginDir(), "manifest.json"))
			if activate {
				fmt.Println(activationMessage(state))
				if state != desktop.Ready {
					os.Exit(3)
				}
			}
		case "catalog":
			tools, e := desktop.Catalog(context.Background(), version)
			if e != nil || json.NewEncoder(os.Stdout).Encode(tools) != nil {
				os.Exit(1)
			}
		case "daemon":
			paths, e := setup.UserPaths()
			if e == nil {
				e = desktop.RunDaemon(context.Background(), paths, version)
			}
			if e != nil {
				fmt.Fprintln(os.Stderr, e)
				os.Exit(1)
			}
		case "serve", "worker", "self-test":
			paths, e := setup.UserPaths()
			if e != nil {
				os.Exit(1)
			}
			if os.Args[1] != "self-test" {
				// Pre-0.16 gateways invoke "worker". It is now just a compatibility adapter.
				if e := desktop.RunGateway(context.Background(), paths, version); e != nil {
					fmt.Fprintln(os.Stderr, e)
					os.Exit(1)
				}
				return
			}
			secret, _ := paths.Pair()
			h, listenErr := bridge.Start("127.0.0.1:0", secret)
			if listenErr != nil {
				fmt.Fprintln(os.Stderr, listenErr)
			}
			h.RequireVersion(version)
			defer h.Close()
			if err := service.New(version, h, filepath.Join(paths.Home, "Downloads", "LutraDesign"), paths.Codex).Run(context.Background(), &mcp.StdioTransport{}); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		case "dev-plugin":
			p := setup.Paths{Codex: filepath.Join("build", "dev-home")}
			if e := p.BuildPlugin(); e != nil {
				fmt.Fprintln(os.Stderr, e)
				os.Exit(1)
			}
		case "version":
			fmt.Println(version)
		default:
			os.Exit(2)
		}
		return
	}
	paths, err := setup.UserPaths()
	if err != nil {
		notify("无法打开用户目录，请检查本机权限或联系管理员。")
		return
	}
	local := setup.Paths{Home: paths.Home, Codex: filepath.Join(paths.Home, ".lutradesign")}
	if local.Installed() && (paths.Codex == local.Codex || !paths.Installed()) {
		manageLocal(local)
		return
	}
	action := choose(paths.Installed())
	if action == "mcp" {
		installLocal(local)
		return
	}
	if action == "" {
		return
	}
	uninstall := action == "remove"
	var state desktop.Result
	if uninstall {
		err = paths.Uninstall()
	} else {
		state, err = install(paths, true)
	}
	switch {
	case errors.Is(err, setup.ErrConflict), errors.Is(err, setup.ErrConfig), errors.Is(err, setup.ErrKit), errors.Is(err, setup.ErrDiverged), errors.Is(err, setup.ErrRules):
		notify(err.Error())
	case err != nil:
		notify("操作未完成。请关闭其他安装窗口后重试。若仍失败，请检查本机权限或联系管理员。")
	case uninstall:
		notify("已移除 LutraDesign 配置。已打开的会话可能暂时保留旧工具。")
	default:
		manifest := filepath.Join(paths.PluginDir(), "manifest.json")
		ready, guideErr := desktop.Guide(paths, version, guideConfig(paths, "serve"), true)
		if guideErr == nil {
			if ready {
				notify("已连接 LutraDesign Local " + version + "。直接在 Codex 里描述设计需求即可。")
			}
			return
		}
		switch runtime.GOOS {
		case "windows":
			_ = exec.Command("explorer.exe", "/select,", manifest).Start()
		case "darwin":
			_ = exec.Command("/usr/bin/open", "-R", manifest).Start()
		}
		notify(activationMessage(state) + firstUse + manifest)
	}
}
