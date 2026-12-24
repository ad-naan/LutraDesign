package desktop

import (
	"os"
	"strconv"
	"testing"
)

// Opt in on a developer desktop. Never sends a close request.
func TestIdentifyWindowsDesktop(t *testing.T) {
	expected := os.Getenv("LUTRADESIGN_EXPECT_DESKTOP_PID")
	if expected == "" {
		t.Skip("set LUTRADESIGN_EXPECT_DESKTOP_PID for a live identity check")
	}
	p, err := running()
	if err != nil || p.PID == 0 || strconv.Itoa(int(p.PID)) != expected {
		t.Fatalf("desktop pid %d: %v", p.PID, err)
	}
}
