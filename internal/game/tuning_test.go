package game

import "testing"

// TestDefaultTuningMatchesConstants guards the documented defaults: they must
// stay equal to the original constants.
func TestDefaultTuningMatchesConstants(t *testing.T) {
	// Arrange
	want := Tuning{
		PlayerSpeed: 1, ShotSpeed: 4, BombSpeed: 4, BombSpeedFast: 5,
		BombStepTicks: 4, InvaderStep: 2, InvaderLastStep: 3, InvaderDrop: 8,
		SaucerSpeed: 2, SaucerStepTicks: 3,
	}

	// Act
	got := DefaultTuning()

	// Assert
	if got != want {
		t.Errorf("DefaultTuning() = %+v, want %+v", got, want)
	}
	if got.ShotSpeed != ShotSpeed || got.BombSpeed != BombSpeed || got.BombSpeedFast != BombSpeedFast ||
		got.BombStepTicks != BombStepTicks || got.InvaderStep != StepDX || got.InvaderLastStep != LastDX ||
		got.InvaderDrop != DropPixels || got.SaucerSpeed != SaucerSpeed || got.SaucerStepTicks != SaucerStepTicks {
		t.Errorf("DefaultTuning() %+v differs from the constants", got)
	}
}

// TestNewUsesDefaultTuning checks that New and NewWithTuning keep the tuning.
func TestNewUsesDefaultTuning(t *testing.T) {
	// Arrange
	custom := DefaultTuning()
	custom.ShotSpeed = 6

	// Act
	def, cus := New(0), NewWithTuning(0, custom)

	// Assert
	if def.tune != DefaultTuning() {
		t.Errorf("New tuning = %+v, want defaults", def.tune)
	}
	if cus.tune != custom {
		t.Errorf("NewWithTuning tuning = %+v, want %+v", cus.tune, custom)
	}
}

// tuned returns a quiet game (no bombs, no mystery ship) with the given
// tuning, tweaked by f.
func tuned(f func(*Tuning)) *State {
	t := DefaultTuning()
	f(&t)
	s := NewWithTuning(0, t)
	s.fireDelay = 1 << 30
	s.saucerTimer = 1 << 30
	return s
}

func TestPlayerSpeedAndClamping(t *testing.T) {
	// Arrange
	s := tuned(func(t *Tuning) { t.PlayerSpeed = 3 })

	// Act / Assert: moves by the configured speed
	s.Step(Input{Right: true})
	if s.Player.X != PlayerMinX+3 {
		t.Fatalf("right: x=%d, want %d", s.Player.X, PlayerMinX+3)
	}
	s.Step(Input{Left: true})
	if s.Player.X != PlayerMinX {
		t.Fatalf("left: x=%d, want %d", s.Player.X, PlayerMinX)
	}
	// Clamped at the left wall when the step does not divide the distance.
	s.Player.X = PlayerMinX + 1
	s.Step(Input{Left: true})
	if s.Player.X != PlayerMinX {
		t.Errorf("left clamp: x=%d, want %d", s.Player.X, PlayerMinX)
	}
	// Clamped at the right wall.
	s.Player.X = PlayerMaxX - 2
	s.Step(Input{Right: true})
	if s.Player.X != PlayerMaxX {
		t.Errorf("right clamp: x=%d, want %d", s.Player.X, PlayerMaxX)
	}
}

func TestShotSpeedIsConfigurable(t *testing.T) {
	// Arrange
	s := tuned(func(t *Tuning) { t.ShotSpeed = 6 })
	s.Step(Input{Fire: true})
	y0 := s.Shot.Y

	// Act
	s.Step(idle())

	// Assert
	if got := y0 - s.Shot.Y; got != 6 {
		t.Errorf("shot moved %d px per tick, want 6", got)
	}
}

func TestBombSpeedAndPeriodAreConfigurable(t *testing.T) {
	// Arrange: plunger bomb in mid-air, far from shields and the cannon.
	s := armed()
	s.tune.BombSpeed = 7
	s.tune.BombStepTicks = 6
	s.Player.X = PlayerMaxX
	only(s, Plunger)
	s.Bombs[Plunger] = Bomb{State: bombFlying, X: 10, Y: 100, Steps: 1}

	// Act: four step intervals
	run(s, 4*6, idle())

	// Assert: four steps of 7 pixels
	if got := s.Bombs[Plunger].Y - 100; got != 4*7 {
		t.Errorf("bomb fell %d px, want %d", got, 4*7)
	}
}

func TestBombFastSpeedIsConfigurable(t *testing.T) {
	// Arrange
	s := tuned(func(t *Tuning) { t.BombSpeed = 2; t.BombSpeedFast = 7 })

	// Act / Assert
	s.Rack.Alive = BombFastBelow
	if got := s.bombSpeed(); got != 2 {
		t.Errorf("normal bomb speed %d, want 2", got)
	}
	s.Rack.Alive = BombFastBelow - 1
	if got := s.bombSpeed(); got != 7 {
		t.Errorf("fast bomb speed %d, want 7", got)
	}
}

func TestInvaderStepIsConfigurable(t *testing.T) {
	// Arrange
	s := tuned(func(t *Tuning) { t.InvaderStep = 3 })
	if s.Rack.DX != 3 {
		t.Fatalf("initial rack DX=%d, want 3", s.Rack.DX)
	}
	x0 := s.Rack.RefX

	// Act: one complete sweep of 55 invaders plus the move
	run(s, 56, idle())

	// Assert
	if s.Rack.RefX != x0+3 {
		t.Errorf("rack moved %d, want 3", s.Rack.RefX-x0)
	}
}

// edgeInvader leaves one living invader touching the given edge column.
func edgeInvader(s *State, alive int, edge int) {
	for r := range s.Rack.Cells {
		for c := range s.Rack.Cells[r] {
			s.Rack.Cells[r][c].Alive = false
		}
	}
	inv := &s.Rack.Cells[0][0]
	inv.Alive = true
	inv.Frame = 0
	inv.X = edge - invaderExtent[InvaderType(0)][0][0]
	s.Rack.Alive = alive
}

func TestInvaderBumpUsesConfiguredStepsAndDrop(t *testing.T) {
	// Arrange
	tune := func(t *Tuning) { t.InvaderStep = 3; t.InvaderLastStep = 5; t.InvaderDrop = 11 }

	// Act / Assert: right edge reverses with the normal step
	s := tuned(tune)
	edgeInvader(s, 2, EdgeRight)
	s.Rack.MovingRight = true
	s.rackBump()
	if s.Rack.MovingRight || s.Rack.DX != -3 || s.Rack.DY != 11 {
		t.Errorf("right edge: moving=%v DX=%d DY=%d, want false -3 11", s.Rack.MovingRight, s.Rack.DX, s.Rack.DY)
	}
	// Left edge with several invaders: normal step to the right.
	s = tuned(tune)
	edgeInvader(s, 2, EdgeLeft)
	s.Rack.MovingRight = false
	s.rackBump()
	if !s.Rack.MovingRight || s.Rack.DX != 3 || s.Rack.DY != 11 {
		t.Errorf("left edge: moving=%v DX=%d DY=%d, want true 3 11", s.Rack.MovingRight, s.Rack.DX, s.Rack.DY)
	}
	// Left edge with one invader left: the last-invader step.
	s = tuned(tune)
	edgeInvader(s, 1, EdgeLeft)
	s.Rack.MovingRight = false
	s.rackBump()
	if s.Rack.DX != 5 {
		t.Errorf("last invader DX=%d, want 5", s.Rack.DX)
	}
}

func TestSaucerSpeedAndPeriodAreConfigurable(t *testing.T) {
	// Arrange
	s := tuned(func(t *Tuning) { t.SaucerSpeed = 3; t.SaucerStepTicks = 5 })

	// Act / Assert: launch direction and speed
	s.saucerFromLeft = true
	s.launchUFO()
	if s.UFO.X != SaucerLeftStartX || s.UFO.DX != 3 {
		t.Errorf("from left: %+v, want X=%d DX=3", s.UFO, SaucerLeftStartX)
	}
	s.saucerFromLeft = false
	s.launchUFO()
	if s.UFO.X != SaucerRightStart || s.UFO.DX != -3 {
		t.Errorf("from right: %+v, want X=%d DX=-3", s.UFO, SaucerRightStart)
	}
	// Four step intervals move it four steps.
	s.UFO = UFO{State: UFOFlying, X: 100, DX: 3}
	run(s, 4*5, idle())
	if s.UFO.X != 100+4*3 {
		t.Errorf("saucer at %d, want %d", s.UFO.X, 100+4*3)
	}
}

// TestExplicitDefaultTuningReplaysLikeNew shows that passing the default
// tuning explicitly changes nothing, and that a changed tuning does.
func TestExplicitDefaultTuningReplaysLikeNew(t *testing.T) {
	// Arrange
	in := script(20000)
	a, b := New(0), NewWithTuning(0, DefaultTuning())
	fast := DefaultTuning()
	fast.BombSpeed = 6
	fast.ShotSpeed = 5
	c := NewWithTuning(0, fast)

	// Act
	for i, k := range in {
		ea, eb := a.Step(k), b.Step(k)
		c.Step(k)
		// Assert (every tick: state digest and event count)
		if len(ea) != len(eb) || (i%100 == 0 && digest(a) != digest(b)) {
			t.Fatalf("tick %d: default tuning diverged from New", i)
		}
	}

	// Assert
	if digest(a) != digest(b) || a.Tick != b.Tick {
		t.Error("final states differ")
	}
	if digest(c) == digest(a) {
		t.Error("a different tuning produced an identical game")
	}
}
