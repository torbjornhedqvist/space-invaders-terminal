// Package input turns key presses into per-tick game input.
//
// Most terminals report key presses (and auto-repeat) but not releases, so by
// default a key counts as held for a short window after its last event. When
// the terminal does report real key transitions (win32-input-mode), the
// tracker switches to exact held state, which removes the stutter caused by the
// operating system's initial repeat delay.
package input

import (
	"time"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
)

// HoldWindow is how long a key counts as held after its last event when the
// terminal does not report releases.
const HoldWindow = 120 * time.Millisecond

// Watchdog releases a key that the terminal says is down but has produced no
// event for this long (for example after the window lost focus mid-press).
const Watchdog = 2 * time.Second

// Key is a game control.
type Key int

// Controls.
const (
	Left Key = iota
	Right
	Fire
	numKeys
)

// Tracker keeps the held state of the controls.
type Tracker struct {
	until [numKeys]time.Time // timed mode: held until

	exact bool
	down  [numKeys]bool
	since [numKeys]time.Time // when the key last went down
	seen  [numKeys]time.Time // last down event (including repeats)
}

// Exact reports whether real key transitions are in use.
func (t *Tracker) Exact() bool { return t.exact }

// Press records a press or auto-repeat event for k at time now. It is ignored
// once exact transitions are available.
func (t *Tracker) Press(k Key, now time.Time) {
	if k < Left || k >= numKeys || t.exact {
		return
	}
	t.until[k] = now.Add(HoldWindow)
	switch k {
	case Left:
		t.until[Right] = time.Time{}
	case Right:
		t.until[Left] = time.Time{}
	}
}

// Raw records a real key transition and switches to exact mode.
func (t *Tracker) Raw(k Key, down bool, now time.Time) {
	if k < Left || k >= numKeys {
		return
	}
	t.exact = true
	if down {
		if !t.down[k] {
			t.since[k] = now
		}
		t.seen[k] = now
	}
	t.down[k] = down
}

func (t *Tracker) held(k Key, now time.Time) bool {
	return t.down[k] && now.Sub(t.seen[k]) < Watchdog
}

// State returns the controls held at time now.
func (t *Tracker) State(now time.Time) game.Input {
	if t.exact {
		l, r := t.held(Left, now), t.held(Right, now)
		if l && r { // both down: the most recently pressed wins
			if t.since[Left].After(t.since[Right]) {
				r = false
			} else {
				l = false
			}
		}
		return game.Input{Left: l, Right: r, Fire: t.held(Fire, now)}
	}
	return game.Input{
		Left:  now.Before(t.until[Left]),
		Right: now.Before(t.until[Right]),
		Fire:  now.Before(t.until[Fire]),
	}
}

// Reset releases everything that is only inferred. Real key state is kept
// because the matching release event will still arrive.
func (t *Tracker) Reset() {
	t.until = [numKeys]time.Time{}
}
