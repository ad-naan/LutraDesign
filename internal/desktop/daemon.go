package desktop

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"lutradesign/internal/bridge"
	"lutradesign/internal/service"
	"lutradesign/internal/setup"
)

// A lease spans one MCP invocation, including the response. No lease is held
// by tools/list, idle stdio adapters or the Figma plugin's heartbeat.
type leases struct {
	mu       sync.Mutex
	active   int
	last     time.Time
	draining bool
}

func (l *leases) acquire() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.draining {
		return false
	}
	l.active++
	return true
}
func (l *leases) release() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.active--
	l.last = time.Now()
}
func (l *leases) retire(now time.Time, idle time.Duration, changed bool) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if changed || l.active == 0 && now.Sub(l.last) >= idle {
		l.draining = true
	}
	return l.draining && l.active == 0
}

func idleTimeout() time.Duration {
	n, e := strconv.Atoi(os.Getenv("LUTRADESIGN_IDLE_SECONDS"))
	if e == nil && n >= 2 && n <= 3600 {
		return time.Duration(n) * time.Second
	}
	return 5 * time.Minute
}

func serveConnection(c net.Conn, peer peer, l *leases, s *mcp.Server) {
	defer c.Close()
	if peer.authenticate(c, true) != nil || !l.acquire() {
		return
	}
	defer l.release()
	// Signal admission only once the idle timer can no longer retire this daemon.
	if _, e := c.Write([]byte{1}); e != nil {
		return
	}
	_ = s.Run(context.Background(), &mcp.IOTransport{Reader: c, Writer: c})
}

// A plugin which was already open may be between failed polls when the
// daemon wakes. Wait briefly for that existing connection without replaying a job.
func reconnect(h *bridge.Hub) mcp.Middleware {
	until := time.Now().Add(1900 * time.Millisecond)
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if call, ok := req.(*mcp.CallToolRequest); ok && call.Params != nil {
				switch call.Params.Name {
				case "lutradesign_rules", "lutradesign_release", "lutradesign_connect":
				default:
					for time.Now().Before(until) && len(h.Sessions()) == 0 {
						select {
						case <-ctx.Done():
							return nil, ctx.Err()
						case <-time.After(50 * time.Millisecond):
						}
					}
				}
			}
			return next(ctx, method, req)
		}
	}
}

func RunDaemon(ctx context.Context, p setup.Paths, version string) error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	// macOS may resolve /var to /private/var. Keep the registered path as
	// the stable identity, and verify that it points at this running binary.
	path, e := p.RegisteredCommand()
	if e != nil {
		return e
	}
	self, e := os.Stat(exe)
	if e != nil {
		return e
	}
	target, e := os.Stat(path)
	if e != nil || !os.SameFile(self, target) {
		return setup.ErrConflict
	}
	owner, e := runLock(p, "service", false)
	if e != nil || owner == nil {
		return e
	}
	defer owner.Close()
	if e = p.VerifyRegistration(path); e != nil {
		return e
	}
	key, e := p.Pair()
	if e != nil {
		return e
	}
	peer, e := identityFor(p, path)
	if e != nil {
		return e
	}
	hub, e := bridge.StartDesktop(key)
	if e != nil {
		return e
	}
	defer hub.Close()
	hub.RequireVersion(version)
	listener, e := listenLocal(peer.id)
	if e != nil {
		return e
	}
	defer listener.Close()
	idle := idleTimeout()
	srv := service.New(version, hub, filepath.Join(p.Home, "Downloads", "LutraDesign"), p.Codex)
	srv.AddReceivingMiddleware(reconnect(hub))
	l := &leases{last: time.Now()}
	failed := make(chan error, 1)
	go func() {
		for {
			c, e := listener.Accept()
			if e != nil {
				failed <- e
				return
			}
			go serveConnection(c, peer, l, srv)
		}
	}()
	ticker := time.NewTicker(400 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case e := <-failed:
			return e
		case now := <-ticker.C:
			current, e := p.RegisteredCommand()
			changed := !errors.Is(e, setup.ErrUpdating) && (e != nil || current != path)
			// Retire after the last reply on upgrade or removal, even if Codex is open.
			if l.retire(now, idle, changed) {
				return nil
			}
		}
	}
}
