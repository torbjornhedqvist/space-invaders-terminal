//go:build robustcheck

package main

import (
	"os"
	"time"
)

// Built only with -tags robustcheck: SPACE_INVADERS_TEST_PANIC=1 makes the
// game panic on the main goroutine shortly after start-up, with the terminal
// in raw mode, the alternate screen active and the kitty keyboard protocol
// enabled, to check that all of it is restored.
func init() {
	if os.Getenv("SPACE_INVADERS_TEST_PANIC") == "1" {
		testHook = func() {
			time.Sleep(500 * time.Millisecond)
			panic("robustness check: deliberate panic")
		}
	}
}
