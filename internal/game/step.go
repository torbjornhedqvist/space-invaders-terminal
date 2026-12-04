package game

// Step advances the game by one tick and returns the events that occurred.
// The returned slice is only valid until the next call to Step.
func (s *State) Step(in Input) []Event {
	s.events = s.events[:0]
	s.Tick++
	switch s.Phase {
	case PhasePlaying:
		s.stepPlaying(in)
	case PhaseDying:
		s.stepDying()
	case PhaseWaveClear:
		s.PhaseTmr--
		if s.PhaseTmr <= 0 {
			s.Wave++
			s.startWave()
		}
	case PhaseGameOver:
	}
	return s.events
}

func (s *State) stepPlaying(in Input) {
	s.movePlayer(in)
	s.fire(in)
	s.stepShot()
	s.stepExplosions()
	if s.Phase != PhasePlaying {
		return
	}
	s.stepRack()
	if s.Phase != PhasePlaying {
		return
	}
	s.stepMarch()
	if s.fireDelay > 0 {
		s.fireDelay--
	}
	s.stepBombs()
	if s.Phase != PhasePlaying {
		return
	}
	s.stepUFO()
	if s.Rack.Alive == 0 && s.Phase == PhasePlaying {
		s.Phase = PhaseWaveClear
		s.PhaseTmr = WaveClearTicks
		s.emit(EvWaveCleared, 0)
	}
}

func (s *State) stepDying() {
	s.Player.DeathTimer--
	if s.Player.DeathTimer > 0 {
		return
	}
	if s.Lives <= 0 {
		s.Phase = PhaseGameOver
		s.emit(EvGameOver, 0)
		return
	}
	s.Player = Player{X: PlayerMinX}
	s.Shot = PlayerShot{}
	s.Bombs = [3]Bomb{}
	s.rollSkip = true
	s.fireDelay = FireDelay
	s.Phase = PhasePlaying
}

// stepMarch runs the fleet march timer. It only runs during normal play: the
// arcade skips it while the player is exploding and stops it when no invaders
// are left. Each note reloads the delay for the current number of invaders.
func (s *State) stepMarch() {
	if s.Rack.Alive == 0 {
		return
	}
	s.marchTimer--
	if s.marchTimer > 0 {
		return
	}
	s.marchTimer = MarchDelay(s.Rack.Alive)
	s.emit(EvFleetStep, 0)
	s.events[len(s.events)-1].N = s.fleetSteps
	s.fleetSteps++
}

// gameOver ends the game immediately (invaders landed).
func (s *State) gameOver() {
	s.Phase = PhaseGameOver
	s.emit(EvInvaded, 0)
	s.emit(EvGameOver, 0)
}

// hitPlayer starts the player explosion.
func (s *State) hitPlayer() {
	s.Lives--
	s.Phase = PhaseDying
	s.Player.DeathTimer = DeathTicks
	s.emit(EvPlayerHit, 0)
}

// PlayerBlowupFrame returns which of the two explosion bitmaps to show.
func (s *State) PlayerBlowupFrame() int {
	elapsed := DeathTicks - s.Player.DeathTimer
	return (elapsed / DeathFrameLen) % 2
}

func (s *State) movePlayer(in Input) {
	if in.Left && !in.Right {
		s.Player.X = max(s.Player.X-s.tune.PlayerSpeed, PlayerMinX)
	}
	if in.Right && !in.Left {
		s.Player.X = min(s.Player.X+s.tune.PlayerSpeed, PlayerMaxX)
	}
}

func (s *State) fire(in Input) {
	if !in.Fire || s.Shot.State != ShotNone {
		return
	}
	s.Shot = PlayerShot{State: ShotFlying, X: s.Player.X + PlayerShotDX, Y: ShotStartY}
	s.emit(EvPlayerShot, 0)
}

// endShot returns the shot to idle and advances the shot counters that drive
// the mystery ship's score and direction.
func (s *State) endShot() {
	s.Shot = PlayerShot{}
	s.saucerPtr++
	if s.saucerPtr >= saucerScoreWrap {
		s.saucerPtr = 0
	}
	s.shotCount++
	if s.UFO.State == UFONone {
		s.saucerFromLeft = s.shotCount&1 == 1
	}
}

func (s *State) stepShot() {
	sh := &s.Shot
	switch sh.State {
	case ShotNone:
		return
	case ShotBurst, ShotBlocked:
		sh.Timer--
		if sh.Timer <= 0 {
			s.endShot()
		}
		return
	}
	sh.Y -= s.tune.ShotSpeed
	if sh.Y <= ShotCeilingY {
		s.burstShot()
		return
	}
	// First hit wins; the order matches what the bullet meets first in play.
	_ = s.shotHitsInvader() || s.shotHitsUFO() || s.shotHitsShield() || s.shotHitsBomb()
}

// burstShot turns the bullet into a visible burst that blocks firing.
func (s *State) burstShot() {
	s.Shot.State = ShotBurst
	s.Shot.Timer = ShotExplode
}

func (s *State) shotHitsInvader() bool {
	sh := &s.Shot
	for row := 0; row < RackRows; row++ {
		for col := 0; col < RackCols; col++ {
			inv := &s.Rack.Cells[row][col]
			if !inv.Alive {
				continue
			}
			spr := InvaderSprites[InvaderType(row)][inv.Frame]
			if !Overlaps(PlayerShotSprite, sh.X, sh.Y, spr, inv.X, inv.Y) {
				continue
			}
			inv.Alive = false
			s.Rack.Alive--
			pts := InvaderPoints(row)
			s.addScore(pts)
			s.Explode = append(s.Explode, Explosion{X: inv.X, Y: inv.Y, Timer: InvaderExplodeTicks})
			sh.State = ShotBlocked
			sh.Timer = ShotExplode
			s.emit(EvInvaderKilled, pts)
			return true
		}
	}
	return false
}

func (s *State) shotHitsUFO() bool {
	if s.UFO.State != UFOFlying {
		return false
	}
	sh := &s.Shot
	if !Overlaps(PlayerShotSprite, sh.X, sh.Y, SaucerSprite, s.UFO.X, SaucerY) {
		return false
	}
	pts := SaucerScores[s.saucerPtr]
	s.UFO.State = UFOHit
	s.UFO.Timer = SaucerHitTicks
	s.UFO.Score = pts
	s.addScore(pts)
	sh.State = ShotBlocked
	sh.Timer = 1
	s.emit(EvUFOKilled, pts)
	return true
}

func (s *State) shotHitsShield() bool {
	sh := &s.Shot
	for i := range s.Shields {
		shd := &s.Shields[i]
		if shieldHit(shd, PlayerShotSprite, sh.X, sh.Y) {
			erode(shd, PlayerShotExplosion, sh.X-3, sh.Y-3)
			s.burstShot()
			return true
		}
	}
	return false
}

func (s *State) shotHitsBomb() bool {
	sh := &s.Shot
	for t := range s.Bombs {
		b := &s.Bombs[t]
		if b.State != bombFlying {
			continue
		}
		if Overlaps(PlayerShotSprite, sh.X, sh.Y, BombSprites[t][b.Frame], b.X, b.Y) {
			s.burstBomb(t)
			s.burstShot()
			return true
		}
	}
	return false
}

func (s *State) stepExplosions() {
	out := s.Explode[:0]
	for _, e := range s.Explode {
		e.Timer--
		if e.Timer > 0 {
			out = append(out, e)
		}
	}
	s.Explode = out
}
