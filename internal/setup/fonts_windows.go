package setup

import (
	"errors"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const fontRegistry = "SOFTWARE\\Microsoft\\Windows NT\\CurrentVersion\\Fonts"

func userFonts(home string) (string, map[string]bool, error) {
	profile, err := windows.KnownFolderPath(windows.FOLDERID_Profile, 0)
	if err != nil || !strings.EqualFold(filepath.Clean(home), profile) {
		return "", nil, err
	}
	local, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		return "", nil, err
	}
	existing := map[string]bool{}
	for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		k, e := registry.OpenKey(root, fontRegistry, registry.QUERY_VALUE)
		if errors.Is(e, registry.ErrNotExist) {
			continue
		}
		if e != nil {
			return "", nil, e
		}
		names, e := k.ReadValueNames(-1)
		if e != nil {
			k.Close()
			return "", nil, e
		}
		for _, n := range names {
			name, _, _ := strings.Cut(n, " (")
			for _, part := range strings.Split(name, " & ") {
				existing[fontKey(part)] = true
			}
			if path, _, e := k.GetStringValue(n); e == nil {
				existing[fontKey(filepath.Base(path))] = true
			}
		}
		k.Close()
	}
	return filepath.Join(local, "Microsoft", "Windows", "Fonts"), existing, nil
}

func registerFonts(faces []installedFace) error {
	if len(faces) == 0 {
		return nil
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, fontRegistry, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	gdi := windows.NewLazySystemDLL("gdi32.dll")
	add := gdi.NewProc("AddFontResourceW")
	remove := gdi.NewProc("RemoveFontResourceW")
	names := map[string]string{}
	rollback := func(cause error) error {
		for name, path := range names {
			ptr, _ := windows.UTF16PtrFromString(path)
			remove.Call(uintptr(unsafe.Pointer(ptr)))
			if v, _, e := k.GetStringValue(name); e == nil && v == path {
				cause = errors.Join(cause, k.DeleteValue(name))
			}
		}
		return cause
	}
	for _, f := range faces {
		name := f.Name + " (TrueType)"
		if filepath.Ext(f.file) == ".otf" {
			name = f.Name + " (OpenType)"
		}
		if _, _, e := k.GetStringValue(name); !errors.Is(e, registry.ErrNotExist) {
			return rollback(ErrConflict)
		}
		ptr, e := windows.UTF16PtrFromString(f.file)
		if e != nil {
			return rollback(e)
		}
		if e = k.SetStringValue(name, f.file); e != nil {
			return rollback(e)
		}
		names[name] = f.file
		if n, _, _ := add.Call(uintptr(unsafe.Pointer(ptr))); n == 0 {
			return rollback(errors.New("无法启用字体 " + f.Name))
		}
	}
	// WM_FONTCHANGE, bounded wait for unresponsive windows.
	windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW").Call(0xffff, 0x001d, 0, 0, 2, 100, 0)
	return nil
}
