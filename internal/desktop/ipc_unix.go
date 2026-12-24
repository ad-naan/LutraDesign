//go:build darwin || linux

package desktop

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

func tryLock(f *os.File, shared bool) (bool, error) {
	flags := unix.LOCK_EX
	if shared {
		flags = unix.LOCK_SH
	}
	err := unix.Flock(int(f.Fd()), flags|unix.LOCK_NB)
	if errors.Is(err, unix.EWOULDBLOCK) {
		return false, nil
	}
	return err == nil, err
}
func detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

// Keep the socket pathname below macOS' 104-byte limit even with long home paths.
func localPath(id string) (string, error) {
	dir := fmt.Sprintf("/tmp/lutradesign-%d", os.Getuid())
	if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return "", err
	}
	st, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	if !st.IsDir() || st.Mode().Perm() != 0700 || st.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
		return "", os.ErrPermission
	}
	return filepath.Join(dir, id+".sock"), nil
}
func listenLocal(id string) (net.Listener, error) {
	path, err := localPath(id)
	if err != nil {
		return nil, err
	}
	// The caller has the exclusive profile lock. Recover a socket left by a crash.
	if st, e := os.Lstat(path); e == nil {
		if st.Mode()&os.ModeSocket == 0 {
			return nil, os.ErrExist
		}
		if err = os.Remove(path); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(e) {
		return nil, e
	}
	return net.Listen("unix", path)
}
func dialLocal(ctx context.Context, id string) (net.Conn, error) {
	path, err := localPath(id)
	if err != nil {
		return nil, err
	}
	return (&net.Dialer{}).DialContext(ctx, "unix", path)
}
