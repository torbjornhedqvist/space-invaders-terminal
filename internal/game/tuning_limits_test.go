package game

import "testing"

// Limits agreed in the design for the configuration file. The config package
// repeats them in its table; its tests compare against these.
const (
	maxShotSpeed = 6
	maxBombSpeed = 6
)

// overlapSpan returns the first and last vertical positions of mover (placed
// dx pixels from the target's left edge) at which it overlaps the target.
func overlapSpan(mover Bitmap, dx int, target Bitmap) (lo, hi int, ok bool) {
	lo, hi = 1<<30, -1<<30
	for y := -mover.H - 2; y <= target.H+2; y++ {
		if Overlaps(mover, dx, y, target, 0, 0) {
			ok = true
			lo, hi = min(lo, y), max(hi, y)
		}
	}
	return
}

// skippable counts the horizontal alignments of mover and target at which the
// mover touches the target but, moving speed pixels per step, could jump over
// every overlapping position (the overlap is shorter than one step). Collision
// is only tested at the end of a step, so this is how a fast object can pass
// through a thin part of a target.
func skippable(mover, target Bitmap, speed int) (bad, all int) {
	for dx := -mover.W + 1; dx < target.W; dx++ {
		lo, hi, ok := overlapSpan(mover, dx, target)
		if !ok {
			continue
		}
		all++
		if hi-lo+1 < speed {
			bad++
		}
	}
	return
}

// shotTargets and bombTargets list what the fast objects must hit.
func shotTargets() []Bitmap {
	var out []Bitmap
	for ty := range InvaderSprites {
		out = append(out, InvaderSprites[ty][0], InvaderSprites[ty][1])
	}
	return append(out, SaucerSprite)
}

func TestNoSkippingAtDefaultSpeeds(t *testing.T) {
	// Arrange / Act / Assert: the original speeds never jump over a target.
	for _, tg := range shotTargets() {
		if bad, _ := skippable(PlayerShotSprite, tg, ShotSpeed); bad != 0 {
			t.Errorf("default shot skips %d alignments", bad)
		}
	}
	for b := range BombSprites {
		for f := range BombSprites[b] {
			for _, tg := range []Bitmap{PlayerSprite, ShieldTemplate} {
				if bad, _ := skippable(BombSprites[b][f], tg, BombSpeedFast); bad > 10 {
					t.Errorf("fast bomb %d/%d skips %d alignments", b, f, bad)
				}
				if bad, _ := skippable(BombSprites[b][f], tg, BombSpeed); bad != 0 {
					t.Errorf("default bomb %d/%d skips %d alignments", b, f, bad)
				}
			}
		}
	}
}

// TestSkippingStaysRareAtMaximumSpeeds documents why the maxima are 6: at that
// speed only a small share of alignments (thin edge columns) can be jumped
// over, never a whole target. At 8 about a quarter of the shot's would be.
func TestSkippingStaysRareAtMaximumSpeeds(t *testing.T) {
	// Arrange
	const maxShare = 10 // percent

	// Act / Assert: shot
	var bad, all int
	for _, tg := range shotTargets() {
		b, a := skippable(PlayerShotSprite, tg, maxShotSpeed)
		bad, all = bad+b, all+a
	}
	if bad*100 > maxShare*all {
		t.Errorf("shot at speed %d can skip %d of %d alignments", maxShotSpeed, bad, all)
	}
	// Bombs against the cannon.
	bad, all = 0, 0
	for b := range BombSprites {
		for f := range BombSprites[b] {
			x, a := skippable(BombSprites[b][f], PlayerSprite, maxBombSpeed)
			bad, all = bad+x, all+a
		}
	}
	if bad*100 > maxShare*all {
		t.Errorf("bomb at speed %d can skip %d of %d alignments vs the cannon", maxBombSpeed, bad, all)
	}
	// The bound is tight: the next speed up would exceed it.
	b8, a8 := 0, 0
	for _, tg := range shotTargets() {
		b, a := skippable(PlayerShotSprite, tg, 8)
		b8, a8 = b8+b, a8+a
	}
	if b8*100 <= maxShare*a8 {
		t.Error("speed 8 is within the bound; the maximum could be raised")
	}
}

// extreme tunings: the fastest and the slowest game the configuration may ask for.
func fastestTuning() Tuning {
	return Tuning{
		PlayerSpeed: 4, ShotSpeed: maxShotSpeed, BombSpeed: maxBombSpeed, BombSpeedFast: maxBombSpeed,
		BombStepTicks: 3, InvaderStep: 4, InvaderLastStep: 6, InvaderDrop: 16,
		SaucerSpeed: 4, SaucerStepTicks: 1,
	}
}

func slowestTuning() Tuning {
	return Tuning{
		PlayerSpeed: 1, ShotSpeed: 1, BombSpeed: 1, BombSpeedFast: 1,
		BombStepTicks: 12, InvaderStep: 1, InvaderLastStep: 1, InvaderDrop: 1,
		SaucerSpeed: 1, SaucerStepTicks: 12,
	}
}

// checkInvariants fails the test if any object is outside the playfield.
func checkInvariants(t *testing.T, s *State, tick int) {
	t.Helper()
	p := s.Player.X
	if p < PlayerMinX || p > PlayerMaxX {
		t.Fatalf("tick %d: cannon x=%d outside %d-%d", tick, p, PlayerMinX, PlayerMaxX)
	}
	if s.Shot.State == ShotFlying && (s.Shot.Y < 0 || s.Shot.Y > ShotStartY) {
		t.Fatalf("tick %d: shot y=%d", tick, s.Shot.Y)
	}
	for i, b := range s.Bombs {
		if b.State == bombFlying && (b.Y < 0 || b.Y > BombGroundY+maxBombSpeed) {
			t.Fatalf("tick %d: bomb %d y=%d", tick, i, b.Y)
		}
	}
	if s.UFO.State == UFOFlying && (s.UFO.X < SaucerMinX-4 || s.UFO.X > SaucerMaxX+4) {
		t.Fatalf("tick %d: saucer x=%d", tick, s.UFO.X)
	}
	for r := range s.Rack.Cells {
		for c := range s.Rack.Cells[r] {
			if inv := s.Rack.Cells[r][c]; inv.Alive && (inv.X < -InvaderW || inv.X > FieldW) {
				t.Fatalf("tick %d: invader %d,%d x=%d", tick, r, c, inv.X)
			}
		}
	}
}

func TestExtremeTuningsPlayWithoutBreaking(t *testing.T) {
	cases := []struct {
		name string
		tune Tuning
	}{
		{"fastest", fastestTuning()},
		{"slowest", slowestTuning()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			s := NewWithTuning(0, tc.tune)
			kills, shots := 0, 0

			// Act
			for i := 0; i < 90000 && s.Phase != PhaseGameOver; i++ {
				for _, e := range s.Step(bot(s)) {
					switch e.Kind {
					case EvInvaderKilled:
						kills++
					case EvPlayerShot:
						shots++
					}
				}
				checkInvariants(t, s, i)
			}

			// Assert: the game really was played
			if shots == 0 || kills == 0 || s.Score == 0 {
				t.Errorf("shots=%d kills=%d score=%d", shots, kills, s.Score)
			}
			t.Logf("%s: score=%d wave=%d lives=%d phase=%v ticks=%d", tc.name, s.Score, s.Wave, s.Lives, s.Phase, s.Tick)
		})
	}
}

// TestFastShotStillHitsInvaders checks a real shot at the maximum speed
// destroys an invader straight above the cannon.
func TestFastShotStillHitsInvaders(t *testing.T) {
	// Arrange
	s := tuned(func(t *Tuning) { t.ShotSpeed = maxShotSpeed })
	// Column 2 lies in the gap between the first two shields.
	s.Player.X = s.Rack.Cells[0][2].X + 8 - PlayerShotDX

	// Act
	killed := false
	for i := 0; i < 200 && !killed; i++ {
		in := Input{Fire: i == 0}
		killed = hasEvent(s.Step(in), EvInvaderKilled)
	}

	// Assert
	if !killed {
		t.Error("shot at maximum speed never hit the invader above it")
	}
}
