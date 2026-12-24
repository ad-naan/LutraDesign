package main

import (
	"os/exec"
	"strings"
)

// The script is fixed. All message content travels as an argument.
func dialog(text, buttons string) string {
	script := "on run argv\nreturn button returned of (display dialog (item 1 of argv) with title \"LutraDesign " + version + "\" buttons " + buttons + " default button 1)\nend run"
	out, err := exec.Command("/usr/bin/osascript", "-e", script, text).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
func notify(text string) { dialog(text, `{"完成"}`) }

// Button labels are fixed application strings, never user input.
func localChoice(text, first, second string) int {
	switch dialog(text, `{"`+first+`","`+second+`","取消"}`) {
	case first:
		return 1
	case second:
		return 2
	}
	return 0
}

func choose(installed bool) string {
	if !installed {
		switch dialog(welcome, `{"安装通用 MCP","自动配置 Codex","取消"}`) {
		case "安装通用 MCP":
			return "mcp"
		case "自动配置 Codex":
			return "install"
		}
		return ""
	}
	switch dialog("已检测到 LutraDesign。\n\n"+activationNotice, `{"更新或修复","卸载","取消"}`) {
	case "更新或修复":
		return "install"
	case "卸载":
		if dialog("确定卸载 LutraDesign 吗？原设计稿和其他 Codex 配置会保留。", `{"取消","确定卸载"}`) == "确定卸载" {
			return "remove"
		}
	}
	return ""
}
