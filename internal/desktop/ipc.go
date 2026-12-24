package desktop

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"

	"lutradesign/internal/setup"
)

func runLock(p setup.Paths, name string, shared bool) (*os.File, error) {
	dir := filepath.Join(p.Codex, "lutradesign", "run")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, name+".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	ok, err := tryLock(f, shared)
	if !ok {
		f.Close()
		return nil, err
	}
	// Never unlink a lock file. Closing its handle releases the lock, even after a crash.
	return f, nil
}
func held(p setup.Paths, name string) bool {
	f, err := runLock(p, name, false)
	if err != nil {
		return false
	}
	if f == nil {
		return true
	}
	f.Close()
	return false
}
func gatewayKey(path string) string                { return "gateway-" + filepath.Base(path) }
func GatewayReady(p setup.Paths, path string) bool { return held(p, gatewayKey(path)) }

type peer struct {
	id  string
	key []byte
}

func identityFor(p setup.Paths, path string) (peer, error) {
	secret, e := p.Pair()
	if e != nil {
		return peer{}, e
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("lutradesign-ipc-v1\x00" + filepath.Clean(path)))
	key := mac.Sum(nil)
	digest := sha256.Sum256(key)
	return peer{hex.EncodeToString(digest[:20]), key}, nil
}

// Mutual proof over a user-only pipe/socket. Neither the pair secret nor
// reusable credentials appear in process arguments or discovery files.
func (p peer) proof(role byte, a, b []byte) []byte {
	h := hmac.New(sha256.New, p.key)
	h.Write([]byte{role})
	h.Write(a)
	h.Write(b)
	return h.Sum(nil)
}

var errPeer = errors.New("本机服务身份校验失败")

func (p peer) authenticate(c net.Conn, server bool) error {
	if e := c.SetDeadline(time.Now().Add(3 * time.Second)); e != nil {
		return e
	}
	a, b := make([]byte, 32), make([]byte, 32)
	sig := make([]byte, 32)
	if server {
		if _, e := io.ReadFull(c, a); e != nil {
			return e
		}
		rand.Read(b)
		if _, e := c.Write(append(b, p.proof('s', a, b)...)); e != nil {
			return e
		}
		if _, e := io.ReadFull(c, sig); e != nil || !hmac.Equal(sig, p.proof('c', a, b)) {
			return errPeer
		}
	} else {
		rand.Read(a)
		if _, e := c.Write(a); e != nil {
			return e
		}
		if _, e := io.ReadFull(c, b); e != nil {
			return e
		}
		if _, e := io.ReadFull(c, sig); e != nil || !hmac.Equal(sig, p.proof('s', a, b)) {
			return errPeer
		}
		if _, e := c.Write(p.proof('c', a, b)); e != nil {
			return e
		}
	}
	return c.SetDeadline(time.Time{})
}
func (p peer) dial(ctx context.Context) (net.Conn, error) {
	short, cancel := context.WithTimeout(ctx, 400*time.Millisecond)
	defer cancel()
	conn, err := dialLocal(short, p.id)
	if err != nil {
		return nil, err
	}
	if err = p.authenticate(conn, false); err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}
