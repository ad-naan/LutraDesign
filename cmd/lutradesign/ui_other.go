//go:build !windows && !darwin

package main

import "fmt"

func localChoice(text, first, second string) int { notify(text); return 0 }
func notify(text string)                         { fmt.Println(text) }
func choose(bool) string                         { notify("桌面安装只支持 Windows 和 macOS。"); return "" }
