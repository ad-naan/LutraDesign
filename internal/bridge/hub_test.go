package bridge

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestRequestSignatures(t *testing.T) {
	h := &Hub{secret: Key()}
	body := []byte("body")
	stamp := fmt.Sprintf("%d.%s", time.Now().Unix(), strings.Repeat("1", 32))
	mac := h.sign("poll:"+stamp, body)
	if h.verify(stamp, mac, []byte("different")) || h.verify(stamp, h.sign("job:"+stamp, body), body) {
		t.Fatal("accepted modified request or wrong direction")
	}
	if !h.verify(stamp, mac, body) || h.verify(stamp, mac, body) {
		t.Fatal("request must be accepted exactly once")
	}
	old := fmt.Sprintf("%d.%s", time.Now().Unix()-60, strings.Repeat("2", 32))
	if h.verify(old, h.sign("poll:"+old, body), body) {
		t.Fatal("accepted expired poll")
	}
}

func TestSingleFlightCancelAndRetry(t *testing.T) {
	h := &Hub{}
	h.touch("active", true, false, time.Now())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() { _, e := h.Call(ctx, "active", "inspect", nil); result <- e }()
	await := func() *pending {
		t.Helper()
		for i := 0; i < 1000; i++ {
			h.mu.Lock()
			p := h.documents["active"].current
			h.mu.Unlock()
			if p != nil {
				return p
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatal("job not queued")
		return nil
	}
	first := await()
	if _, e := h.Call(ctx, "active", "selection", nil); e == nil {
		t.Fatal("parallel call was accepted")
	}
	cancel()
	if e := <-result; e != context.Canceled {
		t.Fatal(e)
	}
	go func() { _, e := h.Call(context.Background(), "active", "selection", nil); result <- e }()
	next := await()
	if next.job.ID == first.job.ID {
		t.Fatal("reused ID")
	}
	first.reply <- response{Error: "late"}
	next.reply <- response{Data: json.RawMessage("{}")}
	if e := <-result; e != nil {
		t.Fatal(e)
	}
}
