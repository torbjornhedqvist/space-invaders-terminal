package bell

import (
	"testing"
	"time"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
)

type fake struct{ n int }

func (f *fake) Beep() error { f.n++; return nil }

func TestRingsOnImportantEventsOnly(t *testing.T) {
	f := &fake{}
	now := time.Unix(100, 0)
	b := New(f, false, func() time.Time { return now })
	b.Handle([]game.Event{{Kind: game.EvInvaderKilled}, {Kind: game.EvPlayerShot}})
	if f.n != 0 {
		t.Fatal("unimportant events must not ring")
	}
	b.Handle([]game.Event{{Kind: game.EvPlayerHit}})
	if f.n != 1 {
		t.Fatal("player hit must ring")
	}
}

func TestRateLimitAndMute(t *testing.T) {
	f := &fake{}
	now := time.Unix(100, 0)
	b := New(f, false, func() time.Time { return now })
	evs := []game.Event{{Kind: game.EvUFOKilled}, {Kind: game.EvGameOver}}
	b.Handle(evs)
	b.Handle(evs)
	if f.n != 1 {
		t.Fatalf("rate limit: %d rings", f.n)
	}
	now = now.Add(MinGap)
	b.Handle(evs)
	if f.n != 2 {
		t.Fatalf("after gap: %d rings", f.n)
	}
	m := New(f, true, nil)
	m.Handle(evs)
	if f.n != 2 {
		t.Fatal("muted bell rang")
	}
	New(nil, false, nil).Handle(evs) // nil output must not panic
}
