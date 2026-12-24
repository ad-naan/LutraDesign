package bridge

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestParallelDocuments(t *testing.T) {
	h := &Hub{}
	now := time.Now()
	a, b := h.touch("a", true, false, now), h.touch("b", true, false, now)
	if h.Active() != "" || h.State() != "connected" || len(h.Sessions()) != 2 || h.touch("legacy", false, false, now) != nil {
		t.Fatal("ambiguous target or legacy collision")
	}
	type result struct {
		key, body string
		err       error
	}
	results := make(chan result, 2)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	for _, key := range []string{"a", "b"} {
		go func() { r, e := h.Call(ctx, key, "selection", nil); results <- result{key, string(r), e} }()
	}
	for i := 0; i < 500; i++ {
		h.mu.Lock()
		pa, pb := a.current, b.current
		h.mu.Unlock()
		if pa != nil && pb != nil {
			if pa.job.ID == pb.job.ID {
				t.Fatal("reused id")
			}
			pb.reply <- response{Data: json.RawMessage(`"b"`)}
			pa.reply <- response{Data: json.RawMessage(`"a"`)}
			break
		}
		time.Sleep(time.Millisecond)
	}
	for i := 0; i < 2; i++ {
		r := <-results
		if r.err != nil || r.body != `"`+r.key+`"` {
			t.Fatalf("cross document reply %+v", r)
		}
	}
	b.seen = now.Add(-time.Minute)
	h.RequireVersion("next")
	if _, err := h.Call(ctx, "a", "create", nil); err == nil || a.current != nil || ctx.Err() != nil {
		t.Fatal("stale plugin received a mutation")
	}
	if h.Active() != "a" || h.Has("b") || h.touch("b", true, true, now) != nil {
		t.Fatal("expired handle still active")
	}
}
