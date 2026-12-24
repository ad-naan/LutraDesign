package desktop

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestActivation(t *testing.T) {
	for _, tc := range []struct {
		name                               string
		ready, refreshed, declined, starts bool
		want                               Result
		launches                           int
	}{
		{"already active", true, false, false, false, Ready, 0},
		{"live reload", false, true, false, false, Ready, 0},
		{"automatic reopen", false, false, false, true, Ready, 1},
		{"deferred until first conversation", false, false, false, false, Pending, 1},
		{"quit declined", false, false, true, false, Unavailable, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			attempts := 0
			active := tc.ready
			result := activate(func() bool { return active }, func() bool { active = tc.refreshed; return true }, func() error {
				attempts++
				if tc.declined {
					return errors.New("declined")
				}
				active = tc.starts
				return nil
			}, func(time.Duration) bool { return active })
			if result != tc.want || attempts != tc.launches {
				t.Fatalf("result %v launches %d", result, attempts)
			}
		})
	}
}
func TestReloadRPC(t *testing.T) {
	var out bytes.Buffer
	if !refreshRPC(strings.NewReader("{\"id\":1,\"result\":{}}\n{\"method\":\"ready\"}\n{\"id\":2,\"result\":{}}\n"), &out) || !strings.Contains(out.String(), "config/mcpServer/reload") {
		t.Fatal("refresh failed")
	}
	if refreshRPC(strings.NewReader("{\"id\":1,\"result\":{}}\n{\"id\":2,\"error\":{}}\n"), &out) {
		t.Fatal("accepted an error")
	}
}
