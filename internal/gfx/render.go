package gfx

import "github.com/torbjornhedqvist/space-invaders-terminal/internal/game"

// Render draws the playfield of s into f with its top-left corner at pixel
// (ox, oy), using tier t.
func Render(f *Frame, s *game.State, t *Tier, ox, oy int) {
	sp := t.spr

	// Ground line.
	gy := oy + t.Y(GroundY)
	for x := 0; x < t.FieldW(); x++ {
		f.Set(ox+x, gy, colGreen)
	}

	drawShields(f, s, t, ox, oy)

	// Invaders: sprites are centred on their 16-pixel logical window.
	for row := 0; row < game.RackRows; row++ {
		ty := game.InvaderType(row)
		for col := 0; col < game.RackCols; col++ {
			inv := s.Rack.Cells[row][col]
			if !inv.Alive {
				continue
			}
			spr := sp.invader[ty][inv.Frame]
			x := ox + t.X(inv.X+game.InvaderW/2) - spr.W()/2
			f.Blit(spr, x, oy+t.Y(inv.Y), colInvader)
		}
	}
	for _, e := range s.Explode {
		x := ox + t.X(e.X+game.InvaderW/2) - sp.invBoom.W()/2
		f.Blit(sp.invBoom, x, oy+t.Y(e.Y), colInvader)
	}

	drawPlayer(f, s, t, ox, oy)
	drawShot(f, s, t, ox, oy)
	drawBombs(f, s, t, ox, oy)
	drawUFO(f, s, t, ox, oy)
}

func drawPlayer(f *Frame, s *game.State, t *Tier, ox, oy int) {
	sp := t.spr
	if s.Phase == game.PhaseGameOver && s.Lives <= 0 && s.Player.DeathTimer <= 0 {
		return
	}
	spr := sp.player
	if s.Phase == game.PhaseDying {
		spr = sp.plrBoom[s.PlayerBlowupFrame()]
	}
	x := ox + t.X(s.Player.X+game.InvaderW/2) - spr.W()/2
	f.Blit(spr, x, oy+t.Y(game.PlayerY), colGreen)
}

func drawShot(f *Frame, s *game.State, t *Tier, ox, oy int) {
	sp := t.spr
	switch s.Shot.State {
	case game.ShotFlying:
		f.Blit(sp.shot, ox+t.X(s.Shot.X)-sp.shot.W()/2, oy+t.Y(s.Shot.Y), colShot)
	case game.ShotBurst:
		f.Blit(sp.shotBoom, ox+t.X(s.Shot.X)-sp.shotBoom.W()/2, oy+t.Y(s.Shot.Y), colBurst)
	}
}

func drawBombs(f *Frame, s *game.State, t *Tier, ox, oy int) {
	sp := t.spr
	for ty, b := range s.Bombs {
		if !b.Active() {
			continue
		}
		if b.Exploding() {
			f.Blit(sp.bombBoom, ox+t.X(b.X+1)-sp.bombBoom.W()/2, oy+t.Y(b.Y), colBurst)
			continue
		}
		spr := sp.bomb[ty][b.Frame&3]
		f.Blit(spr, ox+t.X(b.X+1)-spr.W()/2, oy+t.Y(b.Y), colBomb)
	}
}

func drawUFO(f *Frame, s *game.State, t *Tier, ox, oy int) {
	sp := t.spr
	switch s.UFO.State {
	case game.UFOFlying:
		f.Blit(sp.ufo, ox+t.X(s.UFO.X+12)-sp.ufo.W()/2, oy+t.Y(game.SaucerY), colRed)
	case game.UFOHit:
		f.Blit(sp.ufoBoom, ox+t.X(s.UFO.X+12)-sp.ufoBoom.W()/2, oy+t.Y(game.SaucerY), colRed)
	}
}

// drawShields downsamples each logical shield: a device pixel is lit when at
// least half of the logical pixels it covers are intact.
func drawShields(f *Frame, s *game.State, t *Tier, ox, oy int) {
	for i := range s.Shields {
		sh := &s.Shields[i]
		x0, y0 := t.X(sh.X), t.Y(sh.Y)
		x1, y1 := t.X(sh.X+22-1)+1, t.Y(sh.Y+16-1)+1
		for dy := y0; dy < y1; dy++ {
			for dx := x0; dx < x1; dx++ {
				if shieldCoverage(sh, t, dx, dy) {
					f.Set(ox+dx, oy+dy, colGreen)
				}
			}
		}
	}
}

// shieldCoverage reports whether device pixel (dx, dy) is at least half
// covered by intact shield pixels.
func shieldCoverage(sh *game.Shield, t *Tier, dx, dy int) bool {
	// Logical span covered by the device pixel: [ceil(d*Den/Num), ceil((d+1)*Den/Num)).
	lx0, lx1 := ceilDiv(dx*t.Den, t.Num), ceilDiv((dx+1)*t.Den, t.Num)
	ly0, ly1 := ceilDiv(dy*t.Den, t.Num), ceilDiv((dy+1)*t.Den, t.Num)
	on, total := 0, 0
	for ly := ly0; ly < ly1; ly++ {
		for lx := lx0; lx < lx1; lx++ {
			total++
			if sh.At(lx-sh.X, ly-sh.Y) {
				on++
			}
		}
	}
	return total > 0 && on*2 >= total
}

func ceilDiv(a, b int) int { return (a + b - 1) / b }
