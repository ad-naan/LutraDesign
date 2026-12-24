// Package desktop applies LutraDesign registrations to the running desktop app.
package desktop

import "time"

type Result int

const (
	Ready Result = iota
	Pending
	Unavailable
)

// An RPC acknowledgement alone does not prove that this desktop has loaded
// this particular build. Existing desktop processes stay open.
func activate(check func() bool, reload func() bool, reopen func() error, wait func(time.Duration) bool) Result {
	if check() {
		return Ready
	}
	delay := 1200 * time.Millisecond
	if reload() {
		delay = 5 * time.Second
	}
	if wait(delay) {
		return Ready
	}
	if reopen() != nil {
		if check() {
			return Ready
		}
		return Unavailable
	}
	if wait(1600 * time.Millisecond) {
		return Ready
	}
	return Pending
}

func Activate(home string, check func() bool) Result {
	wait := func(d time.Duration) bool {
		end := time.Now().Add(d)
		for time.Now().Before(end) {
			if check() {
				return true
			}
			time.Sleep(300 * time.Millisecond)
		}
		return check()
	}
	return activate(check, func() bool { return reload(home) }, reopen, wait)
}
