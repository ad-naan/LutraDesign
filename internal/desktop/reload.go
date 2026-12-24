package desktop

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// Only address an existing Codex control socket. Starting another app-server
// would refresh the wrong process. Verify activation separately via the bridge.
func reload(home string) bool {
	socket := filepath.Join(home, "app-server-control", "app-server-control.sock")
	if _, err := os.Stat(socket); err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, codexPath(), "app-server", "proxy", "--sock", socket)
	quiet(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return false
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return false
	}
	if cmd.Start() != nil {
		return false
	}
	defer func() { stdin.Close(); cancel(); cmd.Wait() }()
	return refreshRPC(stdout, stdin)
}

func refreshRPC(in io.Reader, out io.Writer) bool {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	send := json.NewEncoder(out)
	request := func(id int, method string, params any) bool {
		msg := map[string]any{"jsonrpc": "2.0", "method": method}
		if id != 0 {
			msg["id"] = id
		}
		if params != nil {
			msg["params"] = params
		}
		if send.Encode(msg) != nil {
			return false
		}
		if id == 0 {
			return true
		}
		for scanner.Scan() {
			var reply struct {
				ID     int
				Error  json.RawMessage
				Result json.RawMessage
			}
			if json.Unmarshal(scanner.Bytes(), &reply) != nil {
				return false
			}
			if reply.ID == id {
				return len(reply.Error) == 0 && len(reply.Result) > 0
			}
		}
		return false
	}
	return request(1, "initialize", map[string]any{"clientInfo": map[string]string{"name": "lutradesign_setup", "version": "1.0.0"}}) &&
		request(0, "initialized", nil) && request(2, "config/mcpServer/reload", nil)
}
