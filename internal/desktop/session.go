package desktop

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// A short-lived tool transport for chat hosts with a frozen tool catalog.
// It never starts a model turn, sends chat text or rewrites another thread.
type sessionInput struct {
	Tool      string         `json:"tool"`
	Arguments map[string]any `json:"arguments"`
}

func readRequest(r io.Reader) (sessionInput, error) {
	var q sessionInput
	const limit = 1 << 20
	raw, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || len(raw) > limit {
		return q, errors.New("请求过大")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&q) != nil || decoder.Decode(new(any)) != io.EOF || !strings.HasPrefix(q.Tool, "lutradesign_") || len(q.Tool) > 64 {
		return q, errors.New("需要单个 LutraDesign 工具和结构化参数")
	}
	if q.Arguments == nil {
		q.Arguments = map[string]any{}
	}
	return q, nil
}

type rpcClient struct {
	input  *json.Encoder
	output *bufio.Scanner
	id     int
}

func (c *rpcClient) request(method string, params any, dest any) error {
	c.id++
	msg := map[string]any{"method": method, "params": params, "jsonrpc": "2.0"}
	if dest != nil {
		msg["id"] = c.id
	}
	if err := c.input.Encode(msg); err != nil {
		return err
	}
	if dest == nil {
		return nil
	}
	for c.output.Scan() {
		var m struct {
			ID     int
			Method string
			Error  json.RawMessage
			Result json.RawMessage
		}
		if json.Unmarshal(c.output.Bytes(), &m) != nil || m.Method != "" && m.ID != 0 {
			return errors.New("Codex 请求需要额外处理，已停止")
		}
		if m.ID != c.id {
			continue
		}
		if len(m.Error) > 0 {
			return fmt.Errorf("Codex 没有完成 %s，写入结果请先核对", method)
		}
		return json.Unmarshal(m.Result, dest)
	}
	return errors.New("Codex 连接关闭，操作结果未知，请先检查画板")
}

type toolResponse struct {
	IsError    bool              `json:"isError"`
	Content    []json.RawMessage `json:"content"`
	Structured json.RawMessage   `json:"structuredContent"`
}

func (c *rpcClient) call(thread, tool string, args map[string]any) (json.RawMessage, error) {
	var r toolResponse
	err := c.request("mcpServer/tool/call", map[string]any{"threadId": thread, "server": "lutradesign", "tool": tool, "arguments": args}, &r)
	if err != nil {
		return nil, err
	}
	if r.IsError {
		var failure struct{ Text string }
		if len(r.Content) > 0 {
			_ = json.Unmarshal(r.Content[0], &failure)
		}
		return nil, fmt.Errorf("LutraDesign 操作未完成 %s", failure.Text)
	}
	if len(r.Structured) > 0 && string(r.Structured) != "null" {
		return r.Structured, nil
	}
	if len(r.Content) == 1 {
		return r.Content[0], nil
	}
	return nil, errors.New("未收到工具结果，请先核对画板")
}

func Session(home, version string, reader io.Reader, w io.Writer) error {
	q, err := readRequest(reader)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	return registered(ctx, home, version, func(c *rpcClient, thread string, catalog map[string]json.RawMessage) error {
		return c.dispatch(thread, catalog, version, q, w)
	})
}

type connectedClient func(*rpcClient, string, map[string]json.RawMessage) error

func registered(parent context.Context, home, version string, run connectedClient) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	cmd := exec.CommandContext(ctx, codexPath(), "app-server", "-c", `openai_base_url="http://127.0.0.1:1/v1"`)
	cmd.Dir = home
	quiet(cmd)
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	defer func() { in.Close(); timer := time.AfterFunc(3*time.Second, cancel); defer timer.Stop(); _ = cmd.Wait() }()
	c := rpcClient{input: json.NewEncoder(in), output: bufio.NewScanner(out)}
	c.output.Buffer(make([]byte, 4096), 40<<20)
	init := map[string]any{"clientInfo": map[string]string{"name": "lutradesign_session", "version": version}, "capabilities": map[string]bool{"experimentalApi": true}}
	if err = c.request("initialize", init, new(any)); err != nil {
		return err
	}
	if err = c.request("initialized", map[string]any{}, nil); err != nil {
		return err
	}
	var boot struct{ Thread struct{ ID string } }
	if err = c.request("thread/start", map[string]any{"ephemeral": true, "cwd": home}, &boot); err != nil {
		return err
	}
	thread := boot.Thread.ID
	if thread == "" {
		return errors.New("无法加载 Codex 工具")
	}
	var catalog map[string]json.RawMessage
	for i := 0; i < 40; i++ {
		var list struct {
			Data []struct {
				Name    string
				Tools   map[string]json.RawMessage
				HTTPURL string
			}
		}
		if err = c.request("mcpServerStatus/list", map[string]any{"threadId": thread, "serverName": "lutradesign"}, &list); err != nil {
			return err
		}
		if len(list.Data) == 1 && list.Data[0].Name == "lutradesign" && list.Data[0].HTTPURL == "" && len(list.Data[0].Tools) > 0 {
			catalog = list.Data[0].Tools
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if len(catalog) == 0 {
		return errors.New("Codex 尚未加载 LutraDesign")
	}
	return run(&c, thread, catalog)
}

func (c *rpcClient) dispatch(thread string, catalog map[string]json.RawMessage, version string, q sessionInput, w io.Writer) error {
	var err error
	empty := map[string]any{}
	var status struct {
		Version       string
		Connected     bool
		DocumentCount int
	}
	var raw json.RawMessage
	for i := 0; i < 40; i++ {
		raw, err = c.call(thread, "lutradesign_status", empty)
		if err != nil {
			return err
		}
		if json.Unmarshal(raw, &status) != nil || status.Version != version {
			return errors.New("注册版本不一致，请运行更新或修复")
		}
		if q.Tool == "lutradesign_rules" || q.Tool == "lutradesign_release" || q.Tool == "lutradesign_connect" || q.Tool == "lutradesign_check" && i >= 12 || q.Tool == "lutradesign_status" || q.Tool == "lutradesign_catalog" || status.Connected {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if q.Tool == "lutradesign_rules" || q.Tool == "lutradesign_release" {
		if catalog[q.Tool] == nil {
			return errors.New("当前版本不支持规范管理")
		}
		data, e := c.call(thread, q.Tool, q.Arguments)
		if e != nil {
			return e
		}
		return json.NewEncoder(w).Encode(map[string]any{"transport": "codex-app-server", "version": version, "result": data})
	}
	if q.Tool == "lutradesign_status" || q.Tool == "lutradesign_catalog" || q.Tool == "lutradesign_check" {
		reply := map[string]any{"transport": "codex-app-server", "version": version, "result": raw}
		if q.Tool != "lutradesign_status" {
			names := []string{}
			for name := range catalog {
				names = append(names, name)
			}
			sort.Strings(names)
			if q.Tool == "lutradesign_catalog" {
				reply["result"] = names
				if name, ok := q.Arguments["name"].(string); ok {
					if catalog[name] == nil {
						return errors.New("工具不存在")
					}
					reply["result"] = catalog[name]
				}
			} else {
				reply["tools"] = names
				reply["ready"] = false
				if status.Connected && status.DocumentCount == 1 {
					data, e := c.call(thread, "lutradesign_selection", empty)
					if e != nil {
						return e
					}
					var sel struct{ PluginVersion string }
					if json.Unmarshal(data, &sel) != nil {
						return errors.New("无法读取插件版本")
					}
					reply["selection"] = data
					reply["pluginVersion"] = sel.PluginVersion
					reply["ready"] = sel.PluginVersion == version
				} else if status.DocumentCount > 1 {
					docs, e := c.call(thread, "lutradesign_documents", empty)
					if e != nil {
						return e
					}
					reply["documents"] = docs
				}
			}
		}
		return json.NewEncoder(w).Encode(reply)
	}
	if q.Tool == "lutradesign_connect" {
		if catalog[q.Tool] == nil {
			return errors.New("当前服务不支持自动启动")
		}
		opened, e := c.call(thread, q.Tool, q.Arguments)
		if e != nil {
			return e
		}
		var target struct{ FileKey, Document, PluginVersion string }
		if json.Unmarshal(opened, &target) != nil || target.FileKey == "" || target.PluginVersion != version {
			return errors.New("启动结果无效")
		}
		sel, e := c.call(thread, "lutradesign_selection", map[string]any{"fileKey": target.FileKey})
		if e != nil {
			return e
		}
		var confirmed struct{ FileKey, Document, PluginVersion string }
		if json.Unmarshal(sel, &confirmed) != nil || target != confirmed {
			return errors.New("插件已切换，请重新核对目标文件")
		}
		return json.NewEncoder(w).Encode(map[string]any{"transport": "codex-app-server", "version": version, "pluginVersion": version, "result": opened, "selection": sel})
	}
	if !status.Connected {
		return errors.New("未连接，请在设计文件中打开 LutraDesign Local，或关闭闲置的设计会话")
	}
	if q.Tool == "lutradesign_documents" {
		docs, e := c.call(thread, q.Tool, empty)
		if e != nil {
			return e
		}
		return json.NewEncoder(w).Encode(map[string]any{"transport": "codex-app-server", "version": version, "result": docs})
	}
	selectArgs := map[string]any{}
	if target := q.target(); target != "" {
		selectArgs["fileKey"] = target
	}
	selection, err := c.call(thread, "lutradesign_selection", selectArgs)
	if err != nil {
		return err
	}
	var sel struct {
		PluginVersion string
		FileKey       string
	}
	if json.Unmarshal(selection, &sel) != nil || sel.PluginVersion != version || sel.FileKey == "" {
		return errors.New("插件仍在加载或版本过旧，请核对 LutraDesign Local")
	}
	var data any
	switch q.Tool {
	case "lutradesign_selection":
		data = selection
	default:
		if catalog[q.Tool] == nil {
			return errors.New("当前版本没有这个工具")
		}
		data, err = c.call(thread, q.Tool, q.Arguments)
		if err != nil {
			return err
		}
	}
	return json.NewEncoder(w).Encode(map[string]any{"transport": "codex-app-server", "version": version, "pluginVersion": sel.PluginVersion, "result": data})
}
