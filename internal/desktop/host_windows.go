package desktop

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const family = "OpenAI.Codex_2p2nqsd0c76g0"

var getFamily = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetPackageFamilyName")

func quiet(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

type process struct {
	PID     uint32
	Created windows.Filetime
}

func identity(pid, session uint32) (process, bool) {
	var sid uint32
	if windows.ProcessIdToSessionId(pid, &sid) != nil || sid != session {
		return process{}, false
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return process{}, false
	}
	defer windows.CloseHandle(h)
	var buf [512]uint16
	n := uint32(len(buf))
	code, _, _ := getFamily.Call(uintptr(h), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&buf[0])))
	if code != 0 || windows.UTF16ToString(buf[:]) != family {
		return process{}, false
	}
	n = uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return process{}, false
	}
	path := windows.UTF16ToString(buf[:n])
	// In the Store package app/resources/codex.exe is the CLI.
	if !strings.EqualFold(filepath.Base(filepath.Dir(path)), "app") {
		return process{}, false
	}
	p := process{PID: pid}
	var a, b, c windows.Filetime
	if windows.GetProcessTimes(h, &p.Created, &a, &b, &c) != nil {
		return process{}, false
	}
	return p, true
}

func running() (process, error) {
	var session uint32
	if err := windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session); err != nil {
		return process{}, err
	}
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return process{}, err
	}
	defer windows.CloseHandle(snap)
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	apps := map[uint32]process{}
	parents := map[uint32]uint32{}
	for err = windows.Process32First(snap, &entry); err == nil; err = windows.Process32Next(snap, &entry) {
		name := windows.UTF16ToString(entry.ExeFile[:])
		if !strings.EqualFold(name, "ChatGPT.exe") && !strings.EqualFold(name, "Codex.exe") {
			continue
		}
		if p, ok := identity(entry.ProcessID, session); ok {
			apps[p.PID] = p
			parents[p.PID] = entry.ParentProcessID
		}
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return process{}, err
	}
	var result process
	for pid, p := range apps {
		if _, child := apps[parents[pid]]; child {
			continue
		}
		if result.PID != 0 {
			return process{}, errors.New("multiple desktop instances")
		}
		result = p
	}
	return result, nil
}

// Bring up Codex only if absent. Never close an ongoing conversation.
func reopen() error {
	dir, err := windows.GetWindowsDirectory()
	if err != nil {
		return err
	}
	p, err := running()
	if err != nil || p.PID != 0 {
		return err
	}
	cmd := exec.Command(filepath.Join(dir, "explorer.exe"), "shell:AppsFolder\\"+family+"!App")
	if e := cmd.Start(); e != nil {
		return e
	}
	_ = cmd.Process.Release()
	for i := 0; i < 40; i++ {
		time.Sleep(250 * time.Millisecond)
		if current, e := running(); e == nil && current.PID != 0 && current != p {
			return nil
		}
	}
	return errors.New("desktop launch not observed")
}
