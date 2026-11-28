package game

import (
	"hash/fnv"
	"testing"
)

// script produces a deterministic pseudo-random input sequence (a small LCG,
// independent of the game).
func script(n int) []Input {
	out := make([]Input, n)
	x := uint32(12345)
	for i := range out {
		x = x*1664525 + 1013904223
		out[i] = Input{Left: x>>28&3 == 0, Right: x>>28&3 == 1, Fire: x>>20&7 < 3}
	}
	return out
}

// digest hashes the visible game state.
func digest(s *State) uint64 {
	h := fnv.New64a()
	w := func(v int) {
		h.Write([]byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)})
	}
	w(s.Score)
	w(s.Lives)
	w(s.Wave)
	w(int(s.Phase))
	w(s.Player.X)
	w(s.Rack.RefX)
	w(s.Rack.RefY)
	w(s.Rack.Alive)
	w(s.UFO.X)
	for _, b := range s.Bombs {
		w(int(b.State))
		w(b.X)
		w(b.Y)
	}
	for i := range s.Shields {
		w(countShield(&s.Shields[i]))
	}
	return h.Sum64()
}

func TestReplayIsDeterministic(t *testing.T) {
	in := script(20000)
	a, b := New(0), New(0)
	for _, i := range in {
		a.Step(i)
		b.Step(i)
	}
	if digest(a) != digest(b) {
		t.Fatal("same inputs produced different games")
	}
	c := New(0)
	for _, i := range in[:19999] {
		c.Step(i)
	}
	if digest(c) == digest(a) && a.Tick != c.Tick {
		t.Log("note: digests may coincide for idle ticks")
	}
}

func TestLongPlayNeverPanicsAndStaysInBounds(t *testing.T) {
	s := New(0)
	for _, in := range script(60000) {
		s.Step(in)
		if s.Player.X < PlayerMinX || s.Player.X > PlayerMaxX {
			t.Fatalf("player out of bounds: %d", s.Player.X)
		}
		if s.Rack.Alive < 0 || s.Rack.Alive > 55 {
			t.Fatalf("alive=%d", s.Rack.Alive)
		}
		if s.Phase == PhaseGameOver {
			s = New(s.HiScore)
		}
	}
}

func TestGameOverIsTerminal(t *testing.T) {
	s := New(0)
	s.Phase = PhaseGameOver
	before := digest(s)
	for _, in := range script(100) {
		s.Step(in)
	}
	if digest(s) != before {
		t.Fatal("state changed after game over")
	}
}

func BenchmarkStep(b *testing.B) {
	s := New(0)
	in := script(1024)
	for i := 0; i < b.N; i++ {
		s.Step(in[i%len(in)])
		if s.Phase == PhaseGameOver {
			s = New(0)
		}
	}
}
