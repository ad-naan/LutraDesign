package bridge

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

func (h *Hub) openReply(stamp string, body []byte) ([]byte, error) {
	key, _ := hex.DecodeString(h.sign("reply-key", nil))
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	box, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	iv := sha256.Sum256([]byte(stamp))
	return box.Open(nil, iv[:box.NonceSize()], body, nil)
}

// Sign the exact wire bytes. The install secret never leaves the paired processes.
func (h *Hub) sign(prefix string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(h.secret))
	mac.Write([]byte(prefix + "\n"))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// A short-lived single-use stamp ties each reply to one poll, including empty polls.
func (h *Hub) verify(stamp, signature string, body []byte) bool {
	ts, nonce, ok := strings.Cut(stamp, ".")
	if !ok || len(nonce) != 32 || len(ts) > 12 {
		return false
	}
	now := time.Now().Unix()
	t, err := strconv.ParseInt(ts, 10, 64)
	if err != nil || t < now-30 || t > now+30 || !hmac.Equal([]byte(signature), []byte(h.sign("poll:"+stamp, body))) {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.used == nil {
		h.used = make(map[string]int64)
	}
	for k, exp := range h.used {
		if exp < now {
			delete(h.used, k)
		}
	}
	if _, ok := h.used[stamp]; ok {
		return false
	}
	h.used[stamp] = t + 30
	return true
}
