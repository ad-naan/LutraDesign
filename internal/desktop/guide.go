package desktop

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"html/template"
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

//go:embed guide-icons.png
var guideIcons []byte

type guide struct {
	status atomic.Value
	config string
	reveal func() error
}

func (g *guide) handler(addr, token, version, path string, mac bool) (http.Handler, error) {
	var page bytes.Buffer
	t, err := template.New("setup").Parse(guideHTML)
	if err != nil {
		return nil, err
	}
	if err = t.Execute(&page, struct {
		Version, Manifest, Nonce, Config string
		Mac                              bool
	}{version, path, token, g.config, mac}); err != nil {
		return nil, err
	}
	prefix := "/" + token + "/"

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'nonce-"+token+"'; script-src 'nonce-"+token+"'; connect-src 'self'; img-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		expected := "http://" + addr
		if mac {
			expected = "wails://" + addr
		}
		origin := r.Header.Get("Origin")
		if r.Host != addr || (origin != "" && origin != expected && !(mac && origin == "null")) || r.URL.RawQuery != "" {
			http.NotFound(w, r)
			return
		}
		if r.Method == "POST" && r.URL.Path == prefix+"folder" && r.Header.Get("X-Guide") == token && r.ContentLength <= 0 && g.reveal != nil {
			if err := g.reveal(); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != "GET" {
			http.NotFound(w, r)
			return
		}
		switch r.URL.Path {
		case prefix:
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page.Bytes())
		case prefix + "guide-icons.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write(guideIcons)
		case prefix + "state":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"state": g.status.Load()})
		default:
			http.NotFound(w, r)
			return
		}

	}), nil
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
		if state == "unavailable" && p.Codex != "" {
			report("connecting")
			attempt, cancel := context.WithTimeout(ctx, 2*time.Minute)
			err := watchRegistration(attempt, p.Codex, version, check, report)
			cancel()
			if err == nil {
				continue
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
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

func revealPlugin(path string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer.exe", "/select,", path)
	case "darwin":
		cmd = exec.Command("/usr/bin/open", "-R", path)
	default:
		return errors.New("unsupported system")
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// Guide only exposes setup information, pairing state and a fixed folder action.
func Guide(p setup.Paths, version, config string, codex bool) (bool, error) {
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
	if codex {
		if check() == "ready" {
			return true, nil
		}
		if _, err := launch.Open(context.Background(), p, ""); err == nil {
			for i := 0; i < 6; i++ {
				time.Sleep(250 * time.Millisecond)
				if check() == "ready" {
					return true, nil
				}
			}
		}
	}
	token := bridge.Key()
	manifest := filepath.Join(p.PluginDir(), "manifest.json")
	g := &guide{config: config, reveal: func() error { return revealPlugin(manifest) }}
	g.status.Store("connecting")
	host := "wails.localhost"
	if runtime.GOOS == "darwin" {
		host = "localhost"
	}
	h, e := g.handler(host, token, version, manifest, runtime.GOOS == "darwin")
	if e != nil {
		return false, e
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if !codex {
		p.Codex = ""
	}
	go monitor(ctx, p, version, check, func(s string) { g.status.Store(s) })
	return false, runGuide(h, "/"+token+"/")
}
