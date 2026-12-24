// Package bridge pairs explicitly opened desktop plugins with a local stdio server.
// The browser-facing API only polls typed jobs and replies. It cannot submit jobs.
package bridge

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// The plugin manifest, pollers, installer and stdio service share this list.
func Ports() []int {
	return []int{47831, 47832, 47833, 47834, 47835, 47836, 47837, 47838, 47839, 47840, 47841, 47842}
}
func endpoint(port int) string { return "127.0.0.1:" + strconv.Itoa(port) }
func DesktopRunning(key, installed string) bool {
	for _, port := range Ports() {
		if Running(endpoint(port), key, installed) {
			return true
		}
	}
	return false
}

// Older Codex threads may keep their stdio process alive across upgrades.
func StartDesktop(key string) (*Hub, error) {
	for _, port := range Ports() {
		h, e := Start(endpoint(port), key)
		var op *net.OpError
		if e == nil || !errors.As(e, &op) || op.Op != "listen" {
			return h, e
		}
	}
	return nil, errors.New("所有本机连接均已占用，请关闭闲置的设计会话")
}

type Job struct {
	ID    string `json:"id"`
	Op    string `json:"op"`
	Input any    `json:"input"`
}
type response struct {
	ID    string          `json:"id"`
	Data  json.RawMessage `json:"data"`
	Error string          `json:"error"`
}
type pending struct {
	job   Job
	reply chan response
	sent  bool
}
type Hub struct {
	version   string
	lastHTTP  atomic.Int64
	lastPost  atomic.Int64
	mu        sync.Mutex
	used      map[string]int64
	secret    string
	documents map[string]*document
	server    *http.Server
}

// Connection diagnostics never contain request bodies, pairing keys or document names.
func (h *Hub) State() string {
	if h == nil {
		return "unavailable"
	}
	if len(h.Sessions()) > 0 {
		return "connected"
	}
	if time.Since(time.UnixMilli(h.lastPost.Load())) < 6*time.Second {
		return "pairing_failed"
	}
	if time.Since(time.UnixMilli(h.lastHTTP.Load())) < 6*time.Second {
		return "handshake_pending"
	}
	return "waiting_for_plugin"
}

func Key() string {
	b := make([]byte, 24)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func Start(addr, key string) (*Hub, error) {
	if len(key) != 48 {
		return nil, errors.New("请重新运行 LutraDesign 安装器完成配对")
	}
	ln, e := net.Listen("tcp4", addr)
	if e != nil {
		return nil, e
	}
	if !ln.Addr().(*net.TCPAddr).IP.IsLoopback() {
		ln.Close()
		return nil, errors.New("仅支持本机")
	}
	h := &Hub{secret: key}
	h.server = &http.Server{Addr: ln.Addr().String(), Handler: h, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 8192}
	go h.server.Serve(ln)
	return h, nil
}
func (h *Hub) Close() {
	if h != nil {
		h.server.Close()
	}
}
func (h *Hub) Active() string {
	keys := h.Sessions()
	if len(keys) == 1 {
		return keys[0]
	}
	return ""
}
func (h *Hub) RequireVersion(version string) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.version = version
}

func (h *Hub) Call(ctx context.Context, session, op string, input any) (json.RawMessage, error) {
	if h == nil {
		return nil, errors.New("本机服务未启动，请关闭重复会话或修复安装")
	}
	h.mu.Lock()
	d := h.documents[session]
	if d == nil || time.Since(d.seen) > 6*time.Second {
		h.mu.Unlock()
		return nil, errors.New("请在目标文件启动 LutraDesign 并重新获取选区")
	}
	if h.version != "" && d.version != h.version {
		switch op {
		case "selection", "document", "audit", "inspect", "library", "preview", "export":
		default:
			h.mu.Unlock()
			return nil, errors.New("插件已更新，请在目标文件重新打开 LutraDesign Local 后再修改画板")
		}
	}
	if d.current != nil {
		h.mu.Unlock()
		return nil, errors.New("正在处理另一个任务，请稍候")
	}
	p := &pending{job: Job{Key(), op, input}, reply: make(chan response, 1)}
	d.current = p
	h.mu.Unlock()
	defer func() { h.mu.Lock(); d.current = nil; h.mu.Unlock() }()
	select {
	case r := <-p.reply:
		if r.Error != "" {
			return nil, errors.New(r.Error)
		}
		if !json.Valid(r.Data) {
			return nil, errors.New("插件响应不完整")
		}
		return r.Data, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(40 * time.Second):
		return nil, errors.New("插件超时，操作结果未知，请先检查画板再重试")
	}
}
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/v1/ready" {
		h.readiness(w, r)
		return
	}
	_, port, _ := net.SplitHostPort(h.server.Addr)
	if (r.Host != h.server.Addr && r.Host != "localhost:"+port) || r.URL.Path != "/v1/exchange" {
		http.NotFound(w, r)
		return
	}
	origin := r.Header.Get("Origin")
	if origin != "" && origin != "null" && origin != "https://www.figma.com" && origin != "https://figma.com" {
		w.WriteHeader(403)
		return
	}
	if origin != "" {
		w.Header().Set("Access-Control-Allow-Origin", origin)
	}
	w.Header().Set("Cache-Control", "no-store")
	h.lastHTTP.Store(time.Now().UnixMilli())
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-LutraDesign, X-LutraDesign-Stamp")
		w.Header().Set("Access-Control-Allow-Methods", "POST")
		w.Header().Set("Access-Control-Allow-Private-Network", "true")
		w.WriteHeader(204)
		return
	}
	stamp := r.Header.Get("X-LutraDesign-Stamp")
	if r.Method == "POST" {
		h.lastPost.Store(time.Now().UnixMilli())
	}
	if r.Method != "POST" || len(stamp) > 46 || len(r.Header.Get("X-LutraDesign")) != 64 {
		w.WriteHeader(403)
		return
	}
	body, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 26<<20))
	if e != nil || !h.verify(stamp, r.Header.Get("X-LutraDesign"), body) {
		w.WriteHeader(403)
		return
	}
	body, e = h.openReply(stamp, body)
	if e != nil {
		w.WriteHeader(403)
		return
	}
	var msg struct {
		Session  string    `json:"session"`
		Protocol int       `json:"protocol"`
		Version  string    `json:"version"`
		Reply    *response `json:"reply"`
	}
	if json.Unmarshal(body, &msg) != nil || len(msg.Session) != 32 {
		w.WriteHeader(400)
		return
	}
	if _, e := hex.DecodeString(msg.Session); e != nil {
		w.WriteHeader(400)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	d := h.touch(msg.Session, msg.Protocol == 2, msg.Reply != nil, time.Now())
	if d == nil {
		w.WriteHeader(409)
		return
	}
	d.version = msg.Version
	p := d.current
	out := []byte("{}")
	w.Header().Set("Content-Type", "application/json")
	if msg.Reply != nil {
		if p != nil && p.sent && msg.Reply.ID == p.job.ID {
			select {
			case p.reply <- *msg.Reply:
			default:
			}
		}
	} else if p != nil && !p.sent {
		p.sent = true
		out, _ = json.Marshal(p.job)
	}
	w.Header().Set("Access-Control-Expose-Headers", "X-LutraDesign")
	w.Header().Set("X-LutraDesign", h.sign("job:"+stamp, out))
	w.Write(out)
}
