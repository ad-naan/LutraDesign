package desktop

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"html/template"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"time"

	"lutradesign/internal/bridge"
	"lutradesign/internal/launch"
	"lutradesign/internal/setup"
)

//go:embed guide.html
var guideHTML string

type guide struct {
	status atomic.Value
	last   atomic.Int64
}

func (g *guide) handler(addr, token, version, path string, mac bool) (http.Handler, error) {
	var page bytes.Buffer
	t, err := template.New("setup").Parse(guideHTML)
	if err != nil {
		return nil, err
	}
	if err = t.Execute(&page, struct {
		Version, Manifest, Nonce string
		Mac                      bool
	}{version, path, token, mac}); err != nil {
		return nil, err
	}
	prefix := "/" + token + "/"
	g.last.Store(time.Now().Unix())
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'nonce-"+token+"'; script-src 'nonce-"+token+"'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		origin := r.Header.Get("Origin")
		if r.Host != addr || r.Method != "GET" || (origin != "" && origin != "http://"+addr) || r.URL.RawQuery != "" {
			http.NotFound(w, r)
			return
		}
		switch r.URL.Path {
		case prefix:
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page.Bytes())
		case prefix + "state":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"state": g.status.Load()})
		default:
			http.NotFound(w, r)
			return
		}
		g.last.Store(time.Now().Unix())
	}), nil
}

func openGuide(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("/usr/bin/open", url)
	case "windows":
		cmd = exec.Command("explorer.exe", url)
	default:
		return errors.New("unsupported system")
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// When an existing thread has not picked up the registration, ask Codex to
// load it in an ephemeral context. No model turn or document request.
func watchRegistration(ctx context.Context, home, version string, check func() string, report func(string)) error {
	return registered(ctx, home, version, func(c *rpcClient, thread string, catalog map[string]json.RawMessage) error {
		if catalog["lutradesign_selection"] == nil {
			return errors.New("missing selection")
		}
		raw, e := c.call(thread, "lutradesign_status", map[string]any{})
		if e != nil {
			return e
		}
		var status struct {
			Version   string
			Listening bool
		}
		if json.Unmarshal(raw, &status) != nil || status.Version != version || !status.Listening {
			return errors.New("service unavailable")
		}
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			state := check()
			report(state)
			if state == "unavailable" {
				return errors.New("registration lost")
			}
			if state == "ready" {
				return nil
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
			}
		}
	})
}

func monitor(ctx context.Context, p setup.Paths, version string, check func() string, report func(string)) {
	for ctx.Err() == nil {
		state := check()
		if state == "unavailable" {
			report("connecting")
			attempt, cancel := context.WithTimeout(ctx, 2*time.Minute)
			err := watchRegistration(attempt, p.Codex, version, check, report)
			cancel()
			if err == nil {
				return
			}
			if ctx.Err() != nil {
				return
			}
			report("unavailable")
			select {
			case <-ctx.Done():
				return
			case <-time.After(8 * time.Second):
			}
			continue
		}
		report(state)
		if state == "ready" {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

// Guide serves only the first-use page and a coarse authenticated pairing
// result. It has no endpoint for reading files, issuing jobs or changing config.
func Guide(p setup.Paths, version string) (bool, error) {
	path, e := p.RegisteredCommand()
	if e != nil {
		return false, e
	}
	if e = p.VerifyRegistration(path); e != nil {
		return false, e
	}
	key, e := p.Pair()
	if e != nil {
		return false, e
	}
	check := func() string { return bridge.DesktopState(key, path) }
	if check() == "ready" {
		return true, nil
	}
	// Import or launch at installation time only if a design window is open.
	// If Figma opens later the explicit connect tool handles the first use.
	if _, err := launch.Open(context.Background(), p, ""); err == nil {
		for i := 0; i < 6; i++ {
			time.Sleep(250 * time.Millisecond)
			if check() == "ready" {
				return true, nil
			}
		}
	}
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return false, e
	}
	defer listener.Close()
	token := bridge.Key()
	g := new(guide)
	g.status.Store("connecting")
	host := listener.Addr().String()
	h, e := g.handler(host, token, version, filepath.Join(p.PluginDir(), "manifest.json"), runtime.GOOS == "darwin")
	if e != nil {
		return false, e
	}
	server := http.Server{Handler: h, ReadHeaderTimeout: 3 * time.Second, WriteTimeout: 4 * time.Second, IdleTimeout: 5 * time.Second}
	defer server.Close()
	go server.Serve(listener)
	if e = openGuide("http://" + host + "/" + token + "/"); e != nil {
		return false, e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	go monitor(ctx, p, version, check, func(s string) { g.status.Store(s) })
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return false, nil
		case <-ticker.C:
			if g.status.Load() == "ready" {
				time.Sleep(8 * time.Second)
				return false, nil
			}
			if time.Now().Unix()-g.last.Load() > 60 {
				return false, nil
			}
		}
	}
}
