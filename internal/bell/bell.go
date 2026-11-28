// Package bell maps game events to the terminal bell.
package bell

import (
	"time"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
)

// Beeper is anything that can ring the terminal bell (tcell.Screen does).
type Beeper interface{ Beep() error }

// MinGap is the minimum time between two bells.
const MinGap = 200 * time.Millisecond

// Bell rings for a few important events, rate limited.
type Bell struct {
	out  Beeper
	mute bool
	now  func() time.Time
	last time.Time
}

// New creates a Bell. now may be nil to use the wall clock.
func New(out Beeper, mute bool, now func() time.Time) *Bell {
	if now == nil {
		now = time.Now
	}
	return &Bell{out: out, mute: mute, now: now}
}

// Handle rings the bell for the player hit, UFO destroyed and game over events.
func (b *Bell) Handle(evs []game.Event) {
	if b.mute || b.out == nil {
		return
	}
	for _, e := range evs {
		switch e.Kind {
		case game.EvPlayerHit, game.EvUFOKilled, game.EvGameOver:
			if t := b.now(); t.Sub(b.last) >= MinGap {
				b.last = t
				_ = b.out.Beep()
			}
			return
		}
	}
}
