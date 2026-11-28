package gfx

import (
	"testing"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
)

func count(f *Frame) int {
	n := 0
	for _, c := range f.Px {
		if c != None {
			n++
		}
	}
	return n
}

func TestColorRoundTrip(t *testing.T) {
	r, g, b := RGB(1, 2, 3).Components()
	if r != 1 || g != 2 || b != 3 {
		t.Fatalf("got %d %d %d", r, g, b)
	}
	if RGB(0, 0, 0) == None {
		t.Fatal("black must differ from None")
	}
}

func TestFrameBoundsAndClamp(t *testing.T) {
	f := NewFrame(4, 4)
	f.Set(-1, 0, colGreen)
	f.Set(4, 0, colGreen)
	f.Set(0, 4, colGreen)
	if count(f) != 0 {
		t.Fatal("out of range writes must be ignored")
	}
	f.Set(1, 1, colGreen)
	if f.At(1, 1) != colGreen || f.At(9, 9) != None {
		t.Fatal("At/Set mismatch")
	}
	f.Clear()
	if count(f) != 0 {
		t.Fatal("Clear failed")
	}
	big := NewFrame(1<<20, -5)
	if big.W != MaxFrameDim || big.H != 0 {
		t.Fatalf("clamp: %dx%d", big.W, big.H)
	}
	if (Sprite{}).W() != 0 {
		t.Fatal("empty sprite width")
	}
}

func TestToMono(t *testing.T) {
	f := NewFrame(2, 1)
	f.Set(0, 0, colRed)
	f.ToMono()
	if f.At(0, 0) != Mono || f.At(1, 0) != None {
		t.Fatal("mono conversion wrong")
	}
}

func TestLayoutSizes(t *testing.T) {
	cases := []struct {
		cols, rows int
		ok         bool
	}{
		{119, 50, false}, {120, 49, false}, {120, 50, true}, {200, 60, true}, {1000, 500, true},
	}
	for _, c := range cases {
		l, ok := Compute(c.cols, c.rows)
		if ok != c.ok {
			t.Errorf("%dx%d ok=%v want %v", c.cols, c.rows, ok, c.ok)
			continue
		}
		if ok {
			if l.OX < 0 || l.OY < 0 || l.OY%2 != 0 {
				t.Errorf("%dx%d bad origin %d,%d", c.cols, c.rows, l.OX, l.OY)
			}
			if l.OX+l.Tier.FieldW() > l.PixW || l.OY+l.Tier.FieldH() > l.PixH {
				t.Errorf("%dx%d field does not fit", c.cols, c.rows)
			}
		}
	}
	l, _ := Compute(120, 50)
	if l.Tier.FieldW() != 84 || l.Tier.FieldH() != 96 || l.PixH != 96 {
		t.Fatalf("T1 geometry: %dx%d pix %d", l.Tier.FieldW(), l.Tier.FieldH(), l.PixH)
	}
}

func TestRenderInitialState(t *testing.T) {
	s := game.New(0)
	l, _ := Compute(120, 50)
	f := NewFrame(l.PixW, l.PixH)
	Render(f, s, l.Tier, l.OX, l.OY)
	if count(f) < 300 {
		t.Fatalf("only %d lit pixels", count(f))
	}
	// Player centre pixel is lit in green near the bottom.
	px := l.OX + l.Tier.X(s.Player.X+8)
	py := l.OY + l.Tier.Y(game.PlayerY) + 2
	if f.At(px, py) != colGreen {
		t.Fatalf("player pixel missing at %d,%d", px, py)
	}
	// Nothing is drawn outside the playfield columns.
	for y := 0; y < f.H; y++ {
		if f.At(l.OX-1, y) != None || f.At(l.OX+l.Tier.FieldW(), y) != None {
			t.Fatal("drawing outside playfield")
		}
	}
}

func TestRenderAllStatesWithoutPanic(t *testing.T) {
	l, _ := Compute(120, 50)
	f := NewFrame(l.PixW, l.PixH)
	s := game.New(0)
	in := game.Input{Right: true, Fire: true}
	for i := 0; i < 6000; i++ {
		s.Step(in)
		if i%3 == 0 {
			f.Clear()
			Render(f, s, l.Tier, l.OX, l.OY)
		}
		if s.Phase == game.PhaseGameOver {
			s = game.New(0)
		}
	}
}

func TestShieldDownsampleErodes(t *testing.T) {
	s := game.New(0)
	l, _ := Compute(120, 50)
	f1 := NewFrame(l.PixW, l.PixH)
	Render(f1, s, l.Tier, l.OX, l.OY)
	before := count(f1)
	// Fire into the first shield from below.
	for r := 0; r < game.RackRows; r++ {
		for c := 0; c < game.RackCols; c++ {
			s.Rack.Cells[r][c].Alive = false
		}
	}
	s.Rack.Alive = 0
	s.Player.X = s.Shields[0].X + 11 - game.PlayerShotDX
	s.Step(game.Input{Fire: true})
	for i := 0; i < 40; i++ {
		s.Step(game.Input{})
	}
	f2 := NewFrame(l.PixW, l.PixH)
	Render(f2, s, l.Tier, l.OX, l.OY)
	if count(f2) >= before {
		t.Fatalf("expected fewer lit pixels after shield damage (%d >= %d)", count(f2), before)
	}
}

func TestTierThresholds(t *testing.T) {
	cases := []struct {
		cols, rows int
		want       string
	}{
		{120, 50, "T1"}, {120, 65, "T1"}, {120, 66, "T2"}, {167, 97, "T2"}, {167, 98, "T2"},
		{168, 98, "T3"}, {223, 129, "T3"}, {224, 129, "T3"}, {224, 130, "T4"}, {500, 300, "T4"},
	}
	for _, c := range cases {
		l, ok := Compute(c.cols, c.rows)
		if !ok || l.Tier.Name != c.want {
			t.Errorf("%dx%d: tier %v ok=%v, want %s", c.cols, c.rows, l.Tier, ok, c.want)
		}
	}
}

func TestSpriteSetsConsistent(t *testing.T) {
	for _, tr := range Tiers {
		sp := tr.spr
		for ty := range sp.invader {
			if sp.invader[ty][0].W() != sp.invader[ty][1].W() || len(sp.invader[ty][0]) != len(sp.invader[ty][1]) {
				t.Errorf("%s invader %d frames differ in size", tr.Name, ty)
			}
			for _, f := range sp.invader[ty] {
				checkRect(t, tr.Name, "invader", f)
			}
		}
		for _, s := range []Sprite{sp.invBoom, sp.player, sp.plrBoom[0], sp.plrBoom[1], sp.ufo, sp.ufoBoom, sp.shot, sp.shotBoom, sp.bombBoom} {
			checkRect(t, tr.Name, "sprite", s)
		}
		for ty := range sp.bomb {
			for _, s := range sp.bomb[ty] {
				checkRect(t, tr.Name, "bomb", s)
			}
		}
		// Invader cells must fit the tier's invader pitch (16 logical units).
		pitch := tr.X(16)
		for ty := range sp.invader {
			if sp.invader[ty][0].W() > pitch {
				t.Errorf("%s invader %d wider (%d) than pitch %d", tr.Name, ty, sp.invader[ty][0].W(), pitch)
			}
		}
	}
}

func checkRect(t *testing.T, tier, what string, s Sprite) {
	t.Helper()
	if len(s) == 0 || s.W() == 0 {
		t.Errorf("%s %s is empty", tier, what)
		return
	}
	lit := false
	for _, row := range s {
		if len(row) != s.W() {
			t.Errorf("%s %s has ragged rows", tier, what)
		}
		for _, c := range row {
			if c == '#' {
				lit = true
			}
		}
	}
	if !lit {
		t.Errorf("%s %s has no lit pixels", tier, what)
	}
}

func TestRenderEveryTier(t *testing.T) {
	sizes := [][2]int{{120, 50}, {112 + 8, 66}, {168, 98}, {230, 135}}
	for _, sz := range sizes {
		l, ok := Compute(sz[0], sz[1])
		if !ok {
			t.Fatalf("%v should fit", sz)
		}
		f := NewFrame(l.PixW, l.PixH)
		s := game.New(0)
		in := game.Input{Right: true, Fire: true}
		for i := 0; i < 9000; i++ {
			s.Step(in)
			if i%7 == 0 {
				f.Clear()
				Render(f, s, l.Tier, l.OX, l.OY)
			}
			if s.Phase == game.PhaseGameOver {
				s = game.New(0)
			}
		}
		if count(f) == 0 {
			t.Errorf("%s rendered nothing", l.Tier.Name)
		}
	}
}
