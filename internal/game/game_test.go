package game

import "testing"

func idle() Input { return Input{} }

// run steps the game n ticks with the same input.
func run(s *State, n int, in Input) {
	for i := 0; i < n; i++ {
		s.Step(in)
	}
}

func hasEvent(evs []Event, k EventKind) bool {
	for _, e := range evs {
		if e.Kind == k {
			return true
		}
	}
	return false
}

// quiet makes a state where nothing but the code under test happens: no bombs
// and no UFO.
func quiet() *State {
	s := New(0)
	s.fireDelay = 1 << 30
	s.saucerTimer = 1 << 30
	return s
}

func TestSpritesWellFormed(t *testing.T) {
	for ty := range InvaderSprites {
		for f := 0; f < 2; f++ {
			b := InvaderSprites[ty][f]
			if b.W != 16 || b.H != 8 {
				t.Fatalf("invader %d frame %d size %dx%d", ty, f, b.W, b.H)
			}
			if lo, hi := b.Extent(); hi < lo {
				t.Fatalf("invader %d frame %d is empty", ty, f)
			}
		}
	}
	widths := map[int]int{Octopus: 12, Crab: 11, Squid: 8}
	for ty, w := range widths {
		lo, hi := InvaderSprites[ty][0].Extent()
		if got := hi - lo + 1; got != w {
			t.Errorf("invader type %d frame 0 width = %d, want %d", ty, got, w)
		}
	}
	if lo, hi := PlayerSprite.Extent(); hi-lo+1 != 13 {
		t.Errorf("player width = %d, want 13", hi-lo+1)
	}
}

func TestBitmapBasics(t *testing.T) {
	b := NewBitmap("#.", ".#")
	if !b.At(0, 0) || b.At(1, 0) || b.At(-1, 0) || b.At(5, 5) {
		t.Fatal("At misbehaves")
	}
	if lo, hi := (Bitmap{}).Extent(); lo != 0 || hi != -1 {
		t.Fatal("empty extent")
	}
	if got := NewBitmap(); got.W != 0 {
		t.Fatal("empty bitmap should have zero size")
	}
	if !Overlaps(b, 0, 0, b, 1, 1) {
		t.Fatal("expected overlap at (1,1)")
	}
	if Overlaps(b, 0, 0, b, 5, 5) {
		t.Fatal("unexpected overlap")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("ragged bitmap must panic")
		}
	}()
	NewBitmap("##", "#")
}

func TestNewInitialLayout(t *testing.T) {
	s := New(1234)
	if s.Rack.Alive != 55 || s.Lives != 3 || s.Wave != 1 || s.HiScore != 1234 {
		t.Fatalf("unexpected init: alive=%d lives=%d wave=%d hi=%d", s.Rack.Alive, s.Lives, s.Wave, s.HiScore)
	}
	bl := s.Rack.Cells[0][0]
	if bl.X != 24 || bl.Y != 128 {
		t.Errorf("bottom-left invader at (%d,%d), want (24,128)", bl.X, bl.Y)
	}
	tr := s.Rack.Cells[4][10]
	if tr.X != 24+160 || tr.Y != 64 {
		t.Errorf("top-right invader at (%d,%d), want (184,64)", tr.X, tr.Y)
	}
	if s.Player.X != PlayerMinX {
		t.Errorf("player starts at %d", s.Player.X)
	}
}

func TestRackStartYTable(t *testing.T) {
	cases := map[int]int{1: 128, 2: 152, 3: 168, 4: 176, 6: 176, 7: 184, 9: 184, 10: 152, 11: 168}
	for wave, want := range cases {
		if got := RackStartY(wave); got != want {
			t.Errorf("wave %d: RackStartY=%d want %d", wave, got, want)
		}
	}
}

func TestPlayerMovementAndBounds(t *testing.T) {
	s := quiet()
	run(s, 10, Input{Right: true})
	if s.Player.X != PlayerMinX+10 {
		t.Fatalf("x=%d after 10 ticks right", s.Player.X)
	}
	run(s, 500, Input{Right: true})
	if s.Player.X != PlayerMaxX {
		t.Fatalf("right bound: x=%d", s.Player.X)
	}
	run(s, 500, Input{Left: true})
	if s.Player.X != PlayerMinX {
		t.Fatalf("left bound: x=%d", s.Player.X)
	}
	run(s, 5, Input{Left: true, Right: true})
	if s.Player.X != PlayerMinX {
		t.Fatalf("both keys must cancel: x=%d", s.Player.X)
	}
}

func TestSingleShotAtATime(t *testing.T) {
	s := quiet()
	evs := s.Step(Input{Fire: true})
	if !hasEvent(evs, EvPlayerShot) || s.Shot.State != ShotFlying {
		t.Fatal("shot not fired")
	}
	if s.Shot.X != PlayerMinX+8 {
		t.Errorf("shot x=%d", s.Shot.X)
	}
	y0 := s.Shot.Y
	evs = s.Step(Input{Fire: true})
	if hasEvent(evs, EvPlayerShot) {
		t.Fatal("second shot while first in flight")
	}
	if s.Shot.Y != y0-ShotSpeed {
		t.Errorf("shot moved %d, want %d", y0-s.Shot.Y, ShotSpeed)
	}
}

func TestShotBurstsAtCeilingThenAllowsNext(t *testing.T) {
	s := quiet()
	// Move the cannon under no invader column (far left of rack start).
	s.Step(Input{Fire: true})
	for i := 0; i < 100 && s.Shot.State == ShotFlying; i++ {
		s.Step(idle())
	}
	if s.Shot.State != ShotBurst && s.Shot.State != ShotBlocked {
		t.Fatalf("shot state %v", s.Shot.State)
	}
	if s.Shot.State == ShotBurst {
		for i := 0; i < ShotExplode+1; i++ {
			s.Step(idle())
		}
	}
	if s.Shot.State != ShotNone {
		t.Fatal("shot should be gone")
	}
	evs := s.Step(Input{Fire: true})
	if !hasEvent(evs, EvPlayerShot) {
		t.Fatal("cannot fire after burst finished")
	}
}

// aim moves the cannon so its shot rises through the given pixel column.
func aim(s *State, col int) {
	s.Player.X = col - PlayerShotDX
}

func TestKillScoresByRow(t *testing.T) {
	for row, want := range map[int]int{0: 10, 1: 10, 2: 20, 3: 20, 4: 30} {
		s := quiet()
		// Remove everything below the target in its column so the shot reaches it.
		col := 5
		inv := s.Rack.Cells[row][col]
		for r := 0; r < row; r++ {
			s.Rack.Cells[r][col].Alive = false
			s.Rack.Alive--
		}
		aim(s, inv.X+8)
		s.Step(Input{Fire: true})
		var got []Event
		for i := 0; i < 80 && !hasEvent(got, EvInvaderKilled); i++ {
			got = s.Step(idle())
		}
		if !hasEvent(got, EvInvaderKilled) {
			t.Fatalf("row %d: no kill", row)
		}
		if s.Score != want {
			t.Errorf("row %d: score %d want %d", row, s.Score, want)
		}
		if s.Rack.Cells[row][col].Alive {
			t.Errorf("row %d: invader still alive", row)
		}
		if len(s.Explode) != 1 {
			t.Errorf("row %d: explosion not recorded", row)
		}
	}
}

func TestSweepTakesOneTickPerLivingInvader(t *testing.T) {
	s := quiet()
	startX := s.Rack.RefX
	// 55 steps: cursor goes 0..54, no move yet.
	run(s, 55, idle())
	if s.Rack.RefX != startX {
		t.Fatalf("rack moved too early: %d", s.Rack.RefX)
	}
	run(s, 1, idle())
	if s.Rack.RefX != startX+StepDX {
		t.Fatalf("rack did not move after sweep: %d", s.Rack.RefX)
	}
	// Kill 54 of 55 -> sweep is one tick per remaining invader.
	s = quiet()
	for r := 0; r < RackRows; r++ {
		for c := 0; c < RackCols; c++ {
			if r != 2 || c != 3 {
				s.Rack.Cells[r][c].Alive = false
			}
		}
	}
	s.Rack.Alive = 1
	x0 := s.Rack.RefX
	run(s, 4, idle())
	if s.Rack.RefX == x0 {
		t.Fatal("single invader should sweep almost every tick")
	}
}

func TestInvaderDrawnAtItsOwnTurn(t *testing.T) {
	s := quiet()
	run(s, 56, idle()) // sweep complete and ref moved; invader 0 redrawn
	if s.Rack.Cells[0][0].X != RackStartX+StepDX {
		t.Fatal("first invader should be drawn at new position")
	}
	if s.Rack.Cells[4][10].X != RackStartX+160 {
		t.Fatal("last invader should still be at old position until its turn")
	}
}

func TestRackReversesAndDropsAtEdge(t *testing.T) {
	s := quiet()
	y0 := s.Rack.RefY
	sawLeft := false
	for i := 0; i < 20000 && s.Phase == PhasePlaying; i++ {
		s.Step(idle())
		if !s.Rack.MovingRight {
			sawLeft = true
			break
		}
	}
	if !sawLeft {
		t.Fatal("rack never reversed")
	}
	if s.Rack.DX != -StepDX || s.Rack.DY != DropPixels {
		t.Fatalf("after bump DX=%d DY=%d", s.Rack.DX, s.Rack.DY)
	}
	run(s, 60, idle())
	if s.Rack.RefY != y0+DropPixels {
		t.Fatalf("RefY=%d want %d", s.Rack.RefY, y0+DropPixels)
	}
	if s.Rack.DY != 0 {
		t.Fatal("drop must apply once")
	}
}

func TestLastInvaderMovesFasterRight(t *testing.T) {
	s := quiet()
	for r := 0; r < RackRows; r++ {
		for c := 0; c < RackCols; c++ {
			s.Rack.Cells[r][c].Alive = r == 0 && c == 0
		}
	}
	s.Rack.Alive = 1
	s.Rack.MovingRight = false
	s.Rack.RefX = EdgeLeft - 3
	s.Rack.Cells[0][0].X = EdgeLeft - 3
	s.Rack.Cursor = -1
	s.Step(idle())
	if !s.Rack.MovingRight || s.Rack.DX != LastDX {
		t.Fatalf("dx=%d right=%v", s.Rack.DX, s.Rack.MovingRight)
	}
}

func TestInvadersLandingEndsGame(t *testing.T) {
	s := quiet()
	s.Rack.RefY = LandingY + 8
	s.Rack.Cursor = -1
	evs := s.Step(idle())
	if s.Phase != PhaseGameOver || !hasEvent(evs, EvInvaded) || !hasEvent(evs, EvGameOver) {
		t.Fatalf("phase=%v evs=%v", s.Phase, evs)
	}
	if n := len(s.Step(idle())); n != 0 {
		t.Fatal("no events expected after game over")
	}
}

func TestWaveClearStartsLowerWave(t *testing.T) {
	s := quiet()
	for r := 0; r < RackRows; r++ {
		for c := 0; c < RackCols; c++ {
			s.Rack.Cells[r][c].Alive = false
		}
	}
	s.Rack.Alive = 0
	evs := s.Step(idle())
	if !hasEvent(evs, EvWaveCleared) || s.Phase != PhaseWaveClear {
		t.Fatalf("phase=%v", s.Phase)
	}
	run(s, WaveClearTicks, idle())
	if s.Wave != 2 || s.Phase != PhasePlaying || s.Rack.Alive != 55 {
		t.Fatalf("wave=%d phase=%v alive=%d", s.Wave, s.Phase, s.Rack.Alive)
	}
	if s.Rack.RefY != 152 {
		t.Fatalf("wave 2 RefY=%d want 152", s.Rack.RefY)
	}
}

func TestShotErodesShield(t *testing.T) {
	s := quiet()
	sh := &s.Shields[0]
	before := countShield(sh)
	aim(s, sh.X+11)
	// Clear the rack out of the way so the shot reaches the shield.
	for r := 0; r < RackRows; r++ {
		for c := 0; c < RackCols; c++ {
			s.Rack.Cells[r][c].Alive = false
		}
	}
	s.Rack.Alive = 1
	s.Rack.Cells[4][10].Alive = true
	s.Step(Input{Fire: true})
	for i := 0; i < 40 && s.Shot.State == ShotFlying; i++ {
		s.Step(idle())
	}
	if s.Shot.State != ShotBurst {
		t.Fatalf("shot state %v", s.Shot.State)
	}
	if countShield(sh) >= before {
		t.Fatal("shield not eroded")
	}
}

func countShield(sh *Shield) int {
	n := 0
	for y := 0; y < 16; y++ {
		for x := 0; x < 22; x++ {
			if sh.At(x, y) {
				n++
			}
		}
	}
	return n
}

func TestShieldAtBounds(t *testing.T) {
	var sh Shield
	if sh.At(-1, 0) || sh.At(0, 16) || sh.At(22, 0) {
		t.Fatal("out of range must be false")
	}
	sh.clear(-1, -1) // must not panic
}

func TestExtraLifeOnce(t *testing.T) {
	s := quiet()
	s.Score = 1490
	s.addScore(10)
	if s.Lives != 4 {
		t.Fatalf("lives=%d", s.Lives)
	}
	s.addScore(500)
	if s.Lives != 4 {
		t.Fatal("extra life awarded twice")
	}
	if s.HiScore != s.Score {
		t.Fatal("hi score not tracking")
	}
}

func TestSaucerScorePointerAndWrap(t *testing.T) {
	want := []int{100, 50, 50, 100, 150, 100, 100, 50, 300, 100, 100, 100, 50, 150, 100}
	s := quiet()
	for i := 0; i < len(want)*2; i++ {
		if got := SaucerScores[s.saucerPtr]; got != want[i%len(want)] {
			t.Fatalf("shot %d: score %d want %d", i, got, want[i%len(want)])
		}
		s.Shot = PlayerShot{State: ShotBlocked, Timer: 1}
		s.Step(idle())
	}
}

func TestSaucerDirectionFollowsShotCount(t *testing.T) {
	s := quiet()
	s.endShot()
	if !s.saucerFromLeft {
		t.Fatal("odd shot count: ship should start on the left")
	}
	s.endShot()
	if s.saucerFromLeft {
		t.Fatal("even shot count: ship should start on the right")
	}
}

func TestSaucerLaunchRules(t *testing.T) {
	s := New(0)
	s.fireDelay = 1 << 30
	// Timer must not run while the rack is at its start height.
	s.saucerTimer = 0
	s.Step(idle())
	if s.UFO.State != UFONone {
		t.Fatal("ship launched before the rack descended")
	}
	s.Rack.RefY += DropPixels
	evs := s.Step(idle())
	if s.UFO.State != UFOFlying || !hasEvent(evs, EvUFOLaunched) {
		t.Fatal("ship should launch")
	}
	if s.saucerTimer != SaucerTimer-1 {
		t.Fatalf("timer reload %d", s.saucerTimer)
	}
	// Fewer than 8 invaders: no launch.
	s2 := New(0)
	s2.fireDelay = 1 << 30
	s2.Rack.RefY += DropPixels
	s2.Rack.Alive = SaucerMinAliens - 1
	s2.saucerTimer = 0
	s2.Step(idle())
	if s2.UFO.State != UFONone {
		t.Fatal("launched with too few invaders")
	}
}

func TestSaucerFliesAndLeaves(t *testing.T) {
	s := quiet()
	s.UFO = UFO{State: UFOFlying, X: SaucerRightStart, DX: -SaucerSpeed}
	run(s, 400, idle())
	if s.UFO.State != UFONone {
		t.Fatal("ship should have left the screen")
	}
}

func TestShootingSaucerScoresAndShowsHit(t *testing.T) {
	s := quiet()
	s.Score = 0
	s.saucerPtr = 8 // 300
	s.UFO = UFO{State: UFOFlying, X: 100, DX: 0}
	aim(s, 110)
	// Remove the rack so nothing is in the way.
	for r := 0; r < RackRows; r++ {
		for c := 0; c < RackCols; c++ {
			s.Rack.Cells[r][c].Alive = false
		}
	}
	s.Rack.Alive = 1
	s.Rack.Cells[4][10].Alive = true
	s.Step(Input{Fire: true})
	var got []Event
	for i := 0; i < 80 && s.UFO.State == UFOFlying; i++ {
		got = s.Step(idle())
	}
	if !hasEvent(got, EvUFOKilled) || s.Score != 300 || s.UFO.State != UFOHit || s.UFO.Score != 300 {
		t.Fatalf("score=%d ufo=%+v", s.Score, s.UFO)
	}
	run(s, SaucerHitTicks+1, idle())
	if s.UFO.State != UFONone {
		t.Fatal("hit marker should disappear")
	}
	if s.saucerPtr != 9 {
		t.Fatalf("pointer should advance after the shot ends, got %d", s.saucerPtr)
	}
}

func TestSaucerSpeedIsTwoPixelsPerThreeTicks(t *testing.T) {
	s := quiet()
	s.UFO = UFO{State: UFOFlying, X: 100, DX: SaucerSpeed}
	run(s, 30, idle())
	if got := s.UFO.X - 100; got != 20 {
		t.Fatalf("saucer moved %d px in 30 ticks, want 20", got)
	}
}

// fleetNotes steps the game and returns the ticks at which march notes fell.
func fleetNotes(s *State, ticks int) (at []int, n []int) {
	for i := 1; i <= ticks; i++ {
		for _, e := range s.Step(idle()) {
			if e.Kind == EvFleetStep {
				at = append(at, i)
				n = append(n, e.N)
			}
		}
	}
	return at, n
}

func TestMarchDelayTable(t *testing.T) {
	cases := map[int]int{55: 52, 50: 52, 49: 46, 43: 46, 36: 39, 28: 34, 22: 28, 17: 24,
		13: 21, 10: 19, 9: 16, 8: 16, 7: 14, 6: 13, 5: 12, 4: 11, 3: 9, 2: 7, 1: 5, 0: 0}
	for alive, want := range cases {
		if got := MarchDelay(alive); got != want {
			t.Errorf("MarchDelay(%d) = %d, want %d", alive, got, want)
		}
	}
}

// The march runs on the arcade's own timer, not on the rack sweep: 52 ticks
// per note with a full rack.
func TestMarchFollowsArcadeTimerWithFullRack(t *testing.T) {
	at, n := fleetNotes(quiet(), 52*3)
	if len(at) != 3 || at[0] != 52 || at[1] != 104 || at[2] != 156 {
		t.Fatalf("notes at ticks %v, want [52 104 156]", at)
	}
	for i := range n {
		if n[i] != i {
			t.Fatalf("note counter %v", n)
		}
	}
}

// With one invader left the arcade plays a note every 5 ticks, although the
// rack itself then moves every tick.
func TestMarchWithOneInvader(t *testing.T) {
	s := quiet()
	for r := 0; r < RackRows; r++ {
		for c := 0; c < RackCols; c++ {
			s.Rack.Cells[r][c].Alive = r == 2 && c == 5
		}
	}
	s.Rack.Alive = 1
	s.marchTimer = MarchDelay(1)
	at, _ := fleetNotes(s, 20)
	if len(at) != 4 || at[1]-at[0] != 5 || at[3]-at[2] != 5 {
		t.Fatalf("notes at %v, want every 5 ticks", at)
	}
}

// The delay for the next note uses the invader count when the note plays.
func TestMarchSpeedsUpAsInvadersDie(t *testing.T) {
	s := quiet()
	at, _ := fleetNotes(s, 52)
	if len(at) != 1 {
		t.Fatalf("first note at %v", at)
	}
	killed := 0
	for r := 0; r < RackRows && s.Rack.Alive > 10; r++ {
		for c := 0; c < RackCols && s.Rack.Alive > 10; c++ {
			s.Rack.Cells[r][c].Alive = false
			s.Rack.Alive--
			killed++
		}
	}
	// The pending note still uses the delay chosen at 55 invaders (52 ticks);
	// the one after that uses the 10-invader delay (19 ticks).
	at, _ = fleetNotes(s, 52+19)
	if len(at) != 2 || at[0] != 52 || at[1]-at[0] != 19 {
		t.Fatalf("notes at %v after killing %d, want gaps 52 then 19", at, killed)
	}
}

func TestNoMarchWhileDyingOrClear(t *testing.T) {
	s := quiet()
	s.hitPlayer()
	if at, _ := fleetNotes(s, DeathTicks-1); len(at) != 0 {
		t.Fatalf("march played during the explosion at %v", at)
	}
	s2 := quiet()
	for r := 0; r < RackRows; r++ {
		for c := 0; c < RackCols; c++ {
			s2.Rack.Cells[r][c].Alive = false
		}
	}
	s2.Rack.Alive = 0
	if at, _ := fleetNotes(s2, WaveClearTicks-1); len(at) != 0 {
		t.Fatalf("march played with no invaders at %v", at)
	}
}
