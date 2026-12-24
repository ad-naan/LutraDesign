package launch

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

var user = windows.NewLazySystemDLL("user32.dll")
var findChild = user.NewProc("FindWindowExW")
var wndClass = user.NewProc("GetClassNameW")
var ctrlID = user.NewProc("GetDlgCtrlID")
var wndText = user.NewProc("GetWindowTextW")
var getPID = user.NewProc("GetWindowThreadProcessId")
var enabled = user.NewProc("IsWindowEnabled")
var visible = user.NewProc("IsWindowVisible")
var post = user.NewProc("PostMessageW")
var send = user.NewProc("SendMessageTimeoutW")

func windowString(fn *windows.LazyProc, h uintptr) string {
	var b [512]uint16
	fn.Call(h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return windows.UTF16ToString(b[:])
}
func activeWindow(h uintptr, pid uint32) bool {
	var p uint32
	getPID.Call(h, uintptr(unsafe.Pointer(&p)))
	active, _, _ := enabled.Call(h)
	shown, _, _ := visible.Call(h)
	return pid != 0 && p == pid && shown != 0 && active != 0
}
func dialogOK(h uintptr, pid uint32) bool {
	return activeWindow(h, pid) && windowString(wndClass, h) == "#32770" && windowString(wndText, h) == "Pick extension manifest file"
}

type controls struct{ edit, open, cancel uintptr }

func dialogFields(h uintptr, pid uint32) (controls, error) {
	var out controls
	if !dialogOK(h, pid) {
		return out, errors.New("unknown Figma dialog")
	}
	// Match only the native file name field and its two dialog buttons.
	var walk func(uintptr, int)
	walk = func(parent uintptr, depth int) {
		if depth > 6 {
			return
		}
		var child uintptr
		for {
			child, _, _ = findChild.Call(parent, child, 0, 0)
			if child == 0 {
				return
			}
			if !activeWindow(child, pid) {
				continue
			}
			id, _, _ := ctrlID.Call(child)
			class := windowString(wndClass, child)
			switch {
			case class == "Button" && id == 1:
				out.open = child
			case class == "Button" && id == 2:
				out.cancel = child
			case class == "Edit" && id == 1148:
				out.edit = child
			}
			walk(child, depth+1)
		}
	}
	walk(h, 0)
	return out, nil
}
func fillManifest(h uintptr, pid uint32, path string, confirm bool) error {
	fields, err := dialogFields(h, pid)
	if err != nil || fields.edit == 0 || fields.open == 0 || fields.cancel == 0 {
		return errors.New("file controls missing")
	}
	text, e := windows.UTF16FromString(path)
	if e != nil || len(text) > 8192 {
		return errors.New("invalid path")
	}
	var result uintptr
	ok, _, _ := send.Call(fields.edit, 0x000c, 0, uintptr(unsafe.Pointer(&text[0])), 0x0002, 1000, uintptr(unsafe.Pointer(&result)))
	if ok == 0 || result == 0 {
		return errors.New("cannot set file name")
	}
	buf := make([]uint16, len(text)+1)
	ok, _, _ = send.Call(fields.edit, 0x000d, uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0])), 0x0002, 1000, uintptr(unsafe.Pointer(&result)))
	if ok == 0 || windows.UTF16ToString(buf) != path {
		return errors.New("path verification failed")
	}
	now, e := dialogFields(h, pid)
	if e != nil || fields != now {
		return errors.New("dialog changed")
	}
	button := fields.cancel
	if confirm {
		button = fields.open
	}
	ok, _, _ = post.Call(button, 0x00f5, 0, 0)
	if ok == 0 {
		return errors.New("dialog not confirmed")
	}
	return nil
}
