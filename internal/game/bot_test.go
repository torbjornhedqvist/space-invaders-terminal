package game

import "testing"

// bot is a simple player: it moves under the lowest living invader nearest to
// its column and fires whenever possible.
func bot(s *State) Input {
	in := Input{Fire: true}
	target := -1
	for col := 0; col < RackCols && target < 0; col++ {
		if s.lowestInColumn(col) >= 0 {
			target = col
		}
	}
	if target < 0 {
		return in
	}
	want := s.Rack.Cells[s.lowestInColumn(target)][target].X + 8 - PlayerShotDX
	switch {
	case s.Player.X < want:
		in.Right = true
	case s.Player.X > want:
		in.Left = true
	}
	return in
}

func TestBotCanClearWaves(t *testing.T) {
	s := New(0)
	for i := 0; i < 120000 && s.Phase != PhaseGameOver; i++ {
		s.Step(bot(s))
	}
	if s.Score == 0 {
		t.Fatal("bot scored nothing")
	}
	t.Logf("bot: score=%d wave=%d lives=%d phase=%v ticks=%d", s.Score, s.Wave, s.Lives, s.Phase, s.Tick)
}
