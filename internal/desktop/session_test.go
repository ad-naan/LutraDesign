package desktop

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestSessionTransport(t *testing.T) {
	for _, raw := range []string{`{"tool":"other"}`, `{"tool":"lutradesign_audit","code":"other"}`, `{"tool":"lutradesign_edit"}{}`, strings.Repeat("a", 1<<20+1)} {
		if _, e := readRequest(strings.NewReader(raw)); e == nil {
			t.Fatal("accepted unexpected request")
		}
	}
	if _, e := readRequest(strings.NewReader(`{"tool":"lutradesign_selection"}`)); e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	replies := "{\"method\":\"event\"}\n" + `{"id":1,"result":{"structuredContent":{"ok":true}}}` + "\n"
	c := rpcClient{input: json.NewEncoder(&out), output: bufio.NewScanner(strings.NewReader(replies))}
	data, e := c.call("temporary", "lutradesign_status", map[string]any{})
	if e != nil || string(data) != `{"ok":true}` || !strings.Contains(out.String(), `"server":"lutradesign"`) || strings.Contains(out.String(), "turn/start") {
		t.Fatal(e, out.String())
	}
}
