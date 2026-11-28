package game

import "testing"

// armed returns a state where bombs may drop immediately.
func armed() *State {
	s := New(0)
	s.fireDelay = 0
	s.saucerTimer = 1 << 30
	s.rollSkip = false
	return s
}

// only leaves bomb type t free to drop: the others are parked in a burst state
// that never acts, so the arcade reload rule cannot block t.
func only(s *State, t int) {
	for o := range s.Bombs {
		if o != t {
			s.Bombs[o] = Bomb{State: bombBurst, Timer: 1 << 20}
		}
	}
}

// runUntilBomb steps until the given bomb type is flying.
func runUntilBomb(s *State, t int, max int) bool {
	for i := 0; i < max; i++ {
		s.Step(idle())
		if s.Bombs[t].State == bombFlying {
			return true
		}
	}
	return false
}

func TestRollingBombTargetsPlayerColumn(t *testing.T) {
	s := armed()
	only(s, Rolling)
	s.Player.X = s.Rack.Cells[0][6].X + 8 - PlayerShotDX // under column 6
	if !runUntilBomb(s, Rolling, 10) {
		t.Fatal("no rolling bomb")
	}
	inv := s.Rack.Cells[0][6]
	if s.Bombs[Rolling].X != inv.X+7 {
		t.Fatalf("bomb x=%d, want %d", s.Bombs[Rolling].X, inv.X+7)
	}
}

func TestRollingSkipsFirstAttemptAfterReset(t *testing.T) {
	s := armed()
	only(s, Rolling)
	s.rollSkip = true
	for i := 0; i < 3; i++ {
		s.Step(idle())
	}
	if s.Bombs[Rolling].State != bombIdle {
		t.Fatal("rolling bomb should skip the first attempt")
	}
	if !runUntilBomb(s, Rolling, 10) {
		t.Fatal("rolling bomb should fire afterwards")
	}
}

func TestPlungerAndSquigglyUseColumnTable(t *testing.T) {
	s := armed()
	s.Player.X = PlayerMaxX
	only(s, Plunger)
	if !runUntilBomb(s, Plunger, 10) {
		t.Fatal("no plunger bomb")
	}
	// Plunger starts at table index 0 -> column 1 -> index 0.
	if want := s.Rack.Cells[0][0].X + 7; s.Bombs[Plunger].X != want {
		t.Fatalf("plunger x=%d want %d", s.Bombs[Plunger].X, want)
	}
	if s.colPtr[Plunger] != 1 {
		t.Fatalf("pointer=%d", s.colPtr[Plunger])
	}
	s.Bombs[Plunger] = Bomb{State: bombBurst, Timer: 1 << 20}
	s.Bombs[Squiggly] = Bomb{}
	if !runUntilBomb(s, Squiggly, 10) {
		t.Fatal("no squiggly bomb")
	}
	// Squiggly starts at table index 6 -> column 11 -> index 10.
	if want := s.Rack.Cells[0][10].X + 7; s.Bombs[Squiggly].X != want {
		t.Fatalf("squiggly x=%d want %d", s.Bombs[Squiggly].X, want)
	}
}

func TestColumnPointersWrap(t *testing.T) {
	s := armed()
	s.colPtr[Plunger] = plungerColEnd - 1
	s.colPtr[Squiggly] = squigglyColEnd - 1
	s.tryDropBomb(Plunger)
	s.Bombs[Plunger] = Bomb{}
	s.tryDropBomb(Squiggly)
	if s.colPtr[Plunger] != plungerColStart || s.colPtr[Squiggly] != squigglyColStart {
		t.Fatalf("pointers %v", s.colPtr)
	}
}

func TestEmptyColumnDropsAttempt(t *testing.T) {
	s := armed()
	for r := 0; r < RackRows; r++ {
		s.Rack.Cells[r][0].Alive = false
		s.Rack.Alive--
	}
	s.tryDropBomb(Plunger) // column 1 (index 0) is empty
	if s.Bombs[Plunger].State != bombIdle {
		t.Fatal("bomb should not drop from an empty column")
	}
	if s.colPtr[Plunger] != 1 {
		t.Fatal("pointer advances even if the attempt fails")
	}
}

func TestPlungerDisabledWithOneInvader(t *testing.T) {
	s := armed()
	s.Rack.Alive = 1
	s.tryDropBomb(Plunger)
	if s.Bombs[Plunger].State != bombIdle {
		t.Fatal("plunger must not fire with one invader left")
	}
}

func TestReloadRateTable(t *testing.T) {
	cases := map[int]int{0: 0x30, 200: 0x30, 210: 0x10, 1000: 0x10, 1500: 0x0B, 2500: 0x08, 9999: 0x07}
	for score, want := range cases {
		if got := ReloadRate(score); got != want {
			t.Errorf("score %d: %#x want %#x", score, got, want)
		}
	}
}

func TestReloadGate(t *testing.T) {
	s := armed()
	s.Bombs[Rolling] = Bomb{State: bombFlying, Steps: 5}
	if !s.tooSoon(Plunger) {
		t.Fatal("5 steps <= 0x30: too soon")
	}
	s.Bombs[Rolling].Steps = 0x31
	if s.tooSoon(Plunger) {
		t.Fatal("0x31 steps > 0x30: allowed")
	}
	s.Bombs[Rolling].Steps = 0
	if s.tooSoon(Plunger) {
		t.Fatal("no steps made: allowed")
	}
}

func TestBombSpeedsUpWithFewInvaders(t *testing.T) {
	s := armed()
	if s.bombSpeed() != BombSpeed {
		t.Fatal("normal speed")
	}
	s.Rack.Alive = 8
	if s.bombSpeed() != BombSpeedFast {
		t.Fatal("fast speed with 8 or fewer")
	}
}

func TestBombHitsPlayerCostsLife(t *testing.T) {
	s := armed()
	s.Bombs[Plunger] = Bomb{State: bombFlying, X: s.Player.X + 8, Y: PlayerY - 6, Steps: 1}
	var got []Event
	for i := 0; i < 6; i++ {
		got = append(got, s.Step(idle())...)
	}
	if !hasEvent(got, EvPlayerHit) || s.Lives != 2 || s.Phase != PhaseDying {
		t.Fatalf("lives=%d phase=%v", s.Lives, s.Phase)
	}
}

func TestDeathThenRespawn(t *testing.T) {
	s := armed()
	s.hitPlayer()
	if f := s.PlayerBlowupFrame(); f != 0 {
		t.Fatalf("first frame %d", f)
	}
	run(s, DeathFrameLen, idle())
	if f := s.PlayerBlowupFrame(); f != 1 {
		t.Fatalf("second frame %d", f)
	}
	s.Player.X = 100
	run(s, DeathTicks-DeathFrameLen, idle())
	if s.Phase != PhasePlaying || s.Player.X != PlayerMinX || s.fireDelay != FireDelay {
		t.Fatalf("phase=%v x=%d", s.Phase, s.Player.X)
	}
}

func TestLastLifeGameOver(t *testing.T) {
	s := armed()
	s.Lives = 1
	s.hitPlayer()
	var got []Event
	for i := 0; i < DeathTicks+2; i++ {
		got = append(got, s.Step(idle())...)
	}
	if s.Phase != PhaseGameOver || !hasEvent(got, EvGameOver) {
		t.Fatalf("phase=%v", s.Phase)
	}
}

func TestBombHitsShieldAndErodes(t *testing.T) {
	s := armed()
	sh := &s.Shields[1]
	before := countShield(sh)
	s.Bombs[Squiggly] = Bomb{State: bombFlying, X: sh.X + 10, Y: sh.Y - 9, Steps: 1}
	for i := 0; i < 12 && s.Bombs[Squiggly].State == bombFlying; i++ {
		s.Step(idle())
	}
	if s.Bombs[Squiggly].State != bombBurst {
		t.Fatal("bomb should explode on the shield")
	}
	if countShield(sh) >= before {
		t.Fatal("shield not eroded by bomb")
	}
}

func TestBombBurstsOnGroundAndResets(t *testing.T) {
	s := armed()
	s.Player.X = PlayerMaxX
	s.Bombs[Rolling] = Bomb{State: bombFlying, X: 5, Y: BombGroundY - 3, Steps: 1}
	for i := 0; i < 30 && s.Bombs[Rolling].State != bombIdle; i++ {
		s.Step(idle())
	}
	if s.Bombs[Rolling].State != bombIdle {
		t.Fatal("bomb should have finished")
	}
	if !s.rollSkip && s.Bombs[Rolling].Active() {
		t.Fatal("rolling bomb state wrong")
	}
}

func TestPlayerShotCancelsBomb(t *testing.T) {
	s := armed()
	s.Player.X = 100
	s.Step(Input{Fire: true})
	x := s.Shot.X
	s.Bombs[Plunger] = Bomb{State: bombFlying, X: x - 1, Y: s.Shot.Y - 20, Steps: 1}
	for i := 0; i < 20 && s.Shot.State == ShotFlying; i++ {
		s.Step(idle())
	}
	if s.Shot.State != ShotBurst {
		t.Fatalf("shot state %v", s.Shot.State)
	}
	if !s.Bombs[Plunger].Exploding() && s.Bombs[Plunger].Active() {
		t.Fatal("bomb should be exploding or gone")
	}
}

func TestInvaderErodesShield(t *testing.T) {
	s := armed()
	sh := &s.Shields[0]
	before := countShield(sh)
	s.invaderErodesShields(InvaderSprites[Octopus][0], sh.X, sh.Y)
	if countShield(sh) >= before {
		t.Fatal("invader overlap should erase shield pixels")
	}
}

func TestBombSpeedIsFourPixelsPerStepInterval(t *testing.T) {
	s := armed()
	s.Player.X = PlayerMaxX
	s.Bombs[Plunger] = Bomb{State: bombFlying, X: 10, Y: 100, Steps: 1}
	only(s, Plunger)
	s.Bombs[Plunger] = Bomb{State: bombFlying, X: 10, Y: 100, Steps: 1}
	run(s, 4*BombStepTicks, idle())
	if got := s.Bombs[Plunger].Y - 100; got != 4*BombSpeed {
		t.Fatalf("bomb fell %d px in %d ticks, want %d", got, 4*BombStepTicks, 4*BombSpeed)
	}
}
