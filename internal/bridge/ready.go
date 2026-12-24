package bridge

import (
	"crypto/hmac"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func (h *Hub) ListenAddress() string {
	if h == nil {
		return ""
	}
	return h.server.Addr
}

// The installed filename is the executable digest. Check a fresh challenge
// without transmitting the pairing secret or exposing a document operation.
func (h *Hub) readiness(w http.ResponseWriter, r *http.Request) {
	challenge := r.Header.Get("X-LutraDesign-Challenge")
	_, err := hex.DecodeString(challenge)
	path, e := os.Executable()
	if r.Method != "GET" || r.Host != h.server.Addr || r.Header.Get("Origin") != "" || len(challenge) != 48 || err != nil || e != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-LutraDesign-Proof", h.sign("ready:"+challenge, []byte(filepath.Base(path))))
	state := h.PairingState()
	w.Header().Set("X-LutraDesign-State", state)
	w.Header().Set("X-LutraDesign-State-Proof", h.sign("state:"+challenge+":"+state, []byte(filepath.Base(path))))
	w.WriteHeader(http.StatusNoContent)
}

func Running(addr, secret, executable string) bool {
	ok, _ := probeState(addr, secret, executable)
	return ok
}

func DesktopState(secret, executable string) string {
	result := "unavailable"
	for _, port := range Ports() {
		ok, state := probeState(endpoint(port), secret, executable)
		if ok && state == "ready" {
			return state
		}
		if ok && state != "" && result != "outdated" {
			result = state
		}
	}
	return result
}

func probeState(addr, secret, executable string) (bool, string) {
	if len(secret) != 48 || executable == "" {
		return false, ""
	}
	c := &http.Client{Timeout: 400 * time.Millisecond, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequest("GET", "http://"+addr+"/v1/ready", nil)
	if err != nil {
		return false, ""
	}
	nonce := Key()
	req.Header.Set("X-LutraDesign-Challenge", nonce)
	res, err := c.Do(req)
	if err != nil {
		return false, ""
	}
	defer res.Body.Close()
	expected := (&Hub{secret: secret}).sign("ready:"+nonce, []byte(filepath.Base(executable)))
	if res.StatusCode != 204 || !hmac.Equal([]byte(res.Header.Get("X-LutraDesign-Proof")), []byte(expected)) {
		return false, ""
	}
	state := res.Header.Get("X-LutraDesign-State")
	sig := (&Hub{secret: secret}).sign("state:"+nonce+":"+state, []byte(filepath.Base(executable)))
	if !hmac.Equal([]byte(res.Header.Get("X-LutraDesign-State-Proof")), []byte(sig)) {
		return true, ""
	}
	return true, state
}
