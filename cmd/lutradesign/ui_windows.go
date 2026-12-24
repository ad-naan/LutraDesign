package main

import (
	"golang.org/x/sys/windows"
	"unsafe"
)

var messageBox = windows.NewLazySystemDLL("user32.dll").NewProc("MessageBoxW")

func dialog(text string, flags uintptr) uintptr {
	title, _ := windows.UTF16PtrFromString("LutraDesign  ·  " + version)
	body, _ := windows.UTF16PtrFromString(text)
	value, _, _ := messageBox.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), flags|0x10000)
	return value
}

func notify(text string) { dialog(text, 0x40) }
func localChoice(text, first, second string) int {
	switch dialog(text+"\n\n是："+first+"　　否："+second+"　　取消：退出", 0x23) {
	case 6:
		return 1
	case 7:
		return 2
	}
	return 0
}

func choose(installed bool) string {
	if !installed {
		switch dialog(welcome+"\n\n是：安装通用 MCP　　否：自动配置 Codex　　取消：退出", 0x23) {
		case 6:
			return "mcp"
		case 7:
			if dialog("确认自动配置 Codex？\n"+activationNotice, 0x41) == 1 {
				return "install"
			}
		}
		return ""
	}
	switch dialog("已检测到 LutraDesign。\n\n是　　更新或修复\n否　　卸载\n取消　退出\n\n"+activationNotice, 0x23) {
	case 6:
		return "install"
	case 7:
		if dialog("确定要卸载 LutraDesign 吗？\n原设计稿和其他 Codex 配置会保留。", 0x124) == 6 {
			return "remove"
		}
	}
	return ""
}
