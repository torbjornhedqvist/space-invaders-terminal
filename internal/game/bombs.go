package game

// bombPhase is the tick (mod BombStepTicks) on which each bomb type acts. The
// arcade processes the three shots on separate interrupt ticks, which slows
// them down.
func bombPhase(t int) uint64 { return uint64(t) }

func (s *State) bombSpeed() int {
	if s.Rack.Alive < BombFastBelow {
		return s.tune.BombSpeedFast
	}
	return s.tune.BombSpeed
}

func (s *State) stepBombs() {
	for t := range s.Bombs {
		if s.Tick%uint64(s.tune.BombStepTicks) != bombPhase(t) {
			continue
		}
		b := &s.Bombs[t]
		switch b.State {
		case bombIdle:
			s.tryDropBomb(t)
		case bombFlying:
			s.moveBomb(t)
		case bombBurst:
			b.Timer--
			if b.Timer <= 0 {
				*b = Bomb{}
				if t == Rolling {
					s.rollSkip = true
				}
			}
		}
		if s.Phase != PhasePlaying {
			return
		}
	}
}

// tooSoon implements the arcade reload rule: a new bomb waits until every
// other bomb in flight has made more steps than the reload rate.
func (s *State) tooSoon(t int) bool {
	rate := ReloadRate(s.Score)
	for o := range s.Bombs {
		if o == t {
			continue
		}
		if steps := s.Bombs[o].Steps; steps != 0 && rate >= steps {
			return true
		}
	}
	return false
}

func (s *State) tryDropBomb(t int) {
	if s.fireDelay > 0 {
		return
	}
	if t == Plunger && s.Rack.Alive == 1 {
		return
	}
	if s.tooSoon(t) {
		return
	}
	var col int
	if t == Rolling {
		if s.rollSkip {
			s.rollSkip = false
			return
		}
		col = s.columnOverPlayer()
	} else {
		col = ColumnTable[s.colPtr[t]] - 1
		s.colPtr[t]++
		end, start := plungerColEnd, plungerColStart
		if t == Squiggly {
			end, start = squigglyColEnd, squigglyColStart
		}
		if s.colPtr[t] >= end {
			s.colPtr[t] = start
		}
	}
	row := s.lowestInColumn(col)
	if row < 0 {
		return
	}
	inv := s.Rack.Cells[row][col]
	s.Bombs[t] = Bomb{State: bombFlying, X: inv.X + 7, Y: inv.Y + 10, Steps: 1}
}

// columnOverPlayer returns the rack column (0-based) above the cannon centre.
func (s *State) columnOverPlayer() int {
	c := (s.Player.X + PlayerShotDX - s.Rack.RefX) / RackPitch
	if s.Player.X+PlayerShotDX < s.Rack.RefX {
		c = 0
	}
	return min(max(c, 0), RackCols-1)
}

// lowestInColumn returns the lowest living row in a column, or -1.
func (s *State) lowestInColumn(col int) int {
	for row := 0; row < RackRows; row++ {
		if s.Rack.Cells[row][col].Alive {
			return row
		}
	}
	return -1
}

func (s *State) burstBomb(t int) {
	b := &s.Bombs[t]
	b.State = bombBurst
	b.Timer = BombExplodeTick
}

func (s *State) moveBomb(t int) {
	b := &s.Bombs[t]
	b.Y += s.bombSpeed()
	b.Frame = (b.Frame + 1) % 4
	b.Steps++
	spr := BombSprites[t][b.Frame]

	if Overlaps(spr, b.X, b.Y, PlayerSprite, s.Player.X, PlayerY) {
		s.burstBomb(t)
		s.hitPlayer()
		return
	}
	for i := range s.Shields {
		sh := &s.Shields[i]
		if shieldHit(sh, spr, b.X, b.Y) {
			erode(sh, BombExplosion, b.X-2, b.Y+spr.H-6)
			s.burstBomb(t)
			return
		}
	}
	if b.Y >= BombGroundY {
		s.burstBomb(t)
	}
}
