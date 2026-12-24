package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"lutradesign/internal/service"
	"lutradesign/internal/setup"
)

// One stdio endpoint is required by each host. Only the daemon owns a Hub.
type gateway struct {
	mu                 sync.Mutex
	server             *mcp.Server
	paths              setup.Paths
	exe, version, path string
	names              map[string]bool
	ready              *os.File
}

// Generate schemas from the same registrations as the daemon without binding
// any ports, connecting to Figma or starting a background process.
func Catalog(ctx context.Context, version string) ([]*mcp.Tool, error) {
	a, b := mcp.NewInMemoryTransports()
	srv := service.New(version, nil, "", "")
	ss, e := srv.Connect(ctx, a, nil)
	if e != nil {
		return nil, e
	}
	defer ss.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "lutradesign-catalog", Version: version}, nil)
	cs, e := client.Connect(ctx, b, nil)
	if e != nil {
		return nil, e
	}
	defer cs.Close()
	var tools []*mcp.Tool
	for tool, e := range cs.Tools(ctx, nil) {
		if e != nil {
			return nil, e
		}
		tools = append(tools, tool)
	}
	return tools, nil
}

func (g *gateway) catalog(ctx context.Context, path string) ([]*mcp.Tool, error) {
	if g.exe == path {
		return Catalog(ctx, g.version)
	}
	// A still-open host has an old adapter. Fetch the verified new schema once.
	cmd := exec.CommandContext(ctx, path, "catalog")
	quiet(cmd)
	raw, e := cmd.Output()
	if e != nil {
		return nil, e
	}
	var tools []*mcp.Tool
	if e = json.Unmarshal(raw, &tools); e != nil {
		return nil, e
	}
	return tools, nil
}
func (g *gateway) refresh(ctx context.Context) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	path, e := g.paths.RegisteredCommand()
	if e != nil {
		if !errors.Is(e, setup.ErrUpdating) && g.ready != nil {
			g.ready.Close()
			g.ready = nil
			g.path = ""
		}
		return "", e
	}
	if path == g.path && g.ready != nil {
		return path, nil
	}
	if e = g.paths.VerifyRegistration(path); e != nil {
		return "", e
	}
	start, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	tools, e := g.catalog(start, path)
	if e != nil {
		return "", e
	}
	names := map[string]bool{}
	for _, t := range tools {
		if t == nil || !strings.HasPrefix(t.Name, "lutradesign_") {
			return "", errors.New("未知工具")
		}
		names[t.Name] = true
	}
	if !names["lutradesign_status"] || !names["lutradesign_selection"] {
		return "", errors.New("新版工具列表不完整")
	}
	ready, e := runLock(g.paths, gatewayKey(path), true)
	if e != nil {
		return "", e
	}
	if ready == nil {
		return "", errors.New("正在确认本机连接")
	}
	for _, t := range tools {
		g.server.AddTool(t, g.forward)
	}
	for name := range g.names {
		if !names[name] {
			g.server.RemoveTools(name)
		}
	}
	if g.ready != nil {
		g.ready.Close()
	}
	g.ready, g.path, g.names = ready, path, names
	return path, nil
}

func admitted(ctx context.Context, p peer) (net.Conn, error) {
	c, e := p.dial(ctx)
	if e != nil {
		return nil, e
	}
	c.SetReadDeadline(time.Now().Add(3 * time.Second))
	var ack [1]byte
	if _, e = io.ReadFull(c, ack[:]); e != nil || ack[0] != 1 {
		c.Close()
		return nil, errPeer
	}
	c.SetReadDeadline(time.Time{})
	return c, nil
}

// No tool has been submitted while connecting to the daemon.
func wake(ctx context.Context, p setup.Paths, path string) (net.Conn, error) {
	peer, e := identityFor(p, path)
	if e != nil {
		return nil, e
	}
	var launch *os.File
	defer func() {
		if launch != nil {
			launch.Close()
		}
	}()
	started := false
	for {
		if c, e := admitted(ctx, peer); e == nil {
			return c, nil
		}
		if ctx.Err() != nil {
			return nil, errors.New("本机服务未能及时唤醒，请检查是否正在更新")
		}
		if launch == nil {
			launch, e = runLock(p, "launch", false)
			if e != nil {
				return nil, e
			}
		}
		if launch != nil && !started && !held(p, "service") {
			current, err := p.RegisteredCommand()
			if err != nil || current != path {
				return nil, errors.New("安装版本已变化，请重新检查连接")
			}
			if err = p.VerifyRegistration(path); err != nil {
				return nil, err
			}
			cmd := exec.Command(path, "daemon")
			cmd.Dir = p.Codex
			detach(cmd)
			if err = cmd.Start(); err != nil {
				return nil, err
			}
			go func() { _ = cmd.Wait() }()
			started = true
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(65 * time.Millisecond):
		}
	}
}

// Windows can terminate its entire process tree when a separate Codex host
// quits. Repeat only known, side-effect-free queries if that transport dies.
// Do not retry plugin errors, cancelled calls, writes or unknown future tools.
func safeRead(name string) bool {
	switch name {
	case "lutradesign_status", "lutradesign_rules", "lutradesign_documents", "lutradesign_selection",
		"lutradesign_inspect", "lutradesign_library", "lutradesign_audit", "lutradesign_preview":
		return true
	}
	return false
}

type connectionLost struct{ error }

func (g *gateway) forward(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	result, err := g.once(ctx, req)
	var lost connectionLost
	if err != nil && ctx.Err() == nil && safeRead(req.Params.Name) && errors.As(err, &lost) {
		return g.once(ctx, req)
	}
	return result, err
}
func (g *gateway) once(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path, e := g.refresh(ctx)
	if e != nil {
		return nil, e
	}
	start, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	c, e := wake(start, g.paths, path)
	if e != nil {
		return nil, e
	}
	defer c.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "lutradesign-gateway", Version: g.version}, nil)
	session, e := client.Connect(start, &mcp.IOTransport{Reader: c, Writer: c}, nil)
	if e != nil {
		return nil, connectionLost{e}
	}
	defer session.Close()
	current, e := g.paths.RegisteredCommand()
	if e != nil || current != path {
		return nil, errors.New("新版正在接管连接，请稍后重新读取状态")
	}
	result, e := session.CallTool(ctx, &mcp.CallToolParams{Name: req.Params.Name, Arguments: req.Params.Arguments})
	if e != nil {
		return nil, connectionLost{fmt.Errorf("本机连接中断，操作结果未知，请先核对再重试：%w", e)}
	}
	return result, nil
}

func RunGateway(ctx context.Context, paths setup.Paths, version string) error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	g := &gateway{paths: paths, server: mcp.NewServer(&mcp.Implementation{Name: "lutradesign", Version: version}, nil), version: version, exe: exe}
	if _, e := g.refresh(ctx); e != nil {
		return e
	}
	watch, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-watch.Done():
				return
			case <-ticker.C:
				_, _ = g.refresh(watch)
			}
		}
	}()
	err := g.server.Run(ctx, &mcp.StdioTransport{})
	stop()
	<-done
	g.mu.Lock()
	if g.ready != nil {
		g.ready.Close()
	}
	g.mu.Unlock()
	return err
}
