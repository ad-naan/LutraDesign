// Package launch exposes only the two desktop operations required before
// the plugin can receive authenticated design jobs: import and run Local.
package launch

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
	"lutradesign/internal/setup"
)

type Outcome struct {
	Document string
	Action   string
}

func Open(ctx context.Context, p setup.Paths, expected string) (Outcome, error) {
	if err := p.VerifyLocalPlugin(); err != nil {
		return Outcome{}, errors.New("插件文件校验失败，请运行 LutraDesign 更新或修复")
	}
	if len(expected) > 1024 || strings.ContainsAny(expected, "\n\r\x00") {
		return Outcome{}, errors.New("请核对目标文件名称")
	}
	lock := filepath.Join(p.PluginDir(), ".launching")
	if info, e := os.Lstat(lock); e == nil && info.Mode().IsRegular() && info.Size() == 0 && time.Since(info.ModTime()) > time.Minute {
		_ = os.Remove(lock)
	}
	file, e := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return Outcome{}, errors.New("正在启动 LutraDesign，请稍后检查连接")
	}
	file.Close()
	defer os.Remove(lock)
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	value, err := invoke(ctx, "connect", filepath.Join(p.PluginDir(), "manifest.json"), expected)
	if err != nil {
		if ctx.Err() != nil {
			return Outcome{}, errors.New("等待 Figma 菜单超时，请确认没有其他对话框")
		}
		return Outcome{}, errors.New("未能操作 Figma 桌面菜单，请检查辅助功能权限和当前窗口 (" + err.Error() + ")")
	}
	return parse(value, expected)
}

func parse(value, expected string) (Outcome, error) {
	action, doc, ok := strings.Cut(value, "|")
	switch action {
	case "blocked":
		if len(doc) < 100 && !strings.ContainsAny(doc, "\r\n") {
			return Outcome{}, errors.New("系统没有完成 Figma 菜单操作 (" + doc + ")")
		}
	case "running", "started", "imported":
		if ok && doc != "" && !strings.ContainsAny(doc, "\n\r\x00") && (expected == "" || doc == expected) {
			return Outcome{doc, action}, nil
		}
	case "permission":
		return Outcome{}, errors.New("请在系统设置的隐私与安全性中允许辅助功能和自动化，然后再试")
	case "dialog":
		return Outcome{}, errors.New("Figma 正在等待操作，请先完成或关闭打开的对话框")
	case "mismatch":
		return Outcome{}, errors.New("当前 Figma 窗口和指定文件不一致，请切换至目标文件")
	case "no_window":
		return Outcome{}, errors.New("请在 Figma 桌面版打开目标设计文件，只保留一个主窗口即可")
	case "import":
		return Outcome{}, errors.New("Figma 未确认导入，请在安装页按提示完成首次导入")
	}
	return Outcome{}, errors.New("未能确认当前设计文件或开发插件菜单，请在 Figma 中打开目标设计文件")
}
