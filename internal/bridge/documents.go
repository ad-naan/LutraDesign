package bridge

import (
	"sort"
	"time"
)

// A plugin run gets its own queue. A reply can only settle its originating job.
type document struct {
	version string
	seen    time.Time
	current *pending
	multi   bool
}

func (h *Hub) expire(now time.Time) {
	for key, d := range h.documents {
		if d.current == nil && now.Sub(d.seen) > 6*time.Second {
			delete(h.documents, key)
		}
	}
}

// PairingState is for the installer. It never returns document names or keys.
func (h *Hub) PairingState() string {
	if h == nil {
		return "unavailable"
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.expire(time.Now())
	if len(h.documents) == 0 {
		return "waiting"
	}
	for _, d := range h.documents {
		if h.version != "" && d.version == h.version {
			return "ready"
		}
	}
	return "outdated"
}

func (h *Hub) Sessions() []string {
	keys := []string{}
	if h == nil {
		return keys
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.expire(time.Now())
	for key := range h.documents {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
func (h *Hub) Has(key string) bool {
	if h == nil || key == "" {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.expire(time.Now())
	return h.documents[key] != nil
}

// Caller holds h.mu. Legacy plugin versions support only a single document.
func (h *Hub) touch(key string, multi, reply bool, now time.Time) *document {
	if h.documents == nil {
		h.documents = map[string]*document{}
	}
	h.expire(now)
	d := h.documents[key]
	if d == nil {
		if reply || len(h.documents) >= 16 {
			return nil
		}
		for _, other := range h.documents {
			if !multi || !other.multi {
				return nil
			}
		}
		d = &document{multi: multi}
		h.documents[key] = d
	}
	d.seen = now
	return d
}
