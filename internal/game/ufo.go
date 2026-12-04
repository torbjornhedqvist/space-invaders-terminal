package game

func (s *State) stepUFO() {
	u := &s.UFO
	switch u.State {
	case UFOFlying:
		if s.Tick%uint64(s.tune.SaucerStepTicks) != bombPhase(Squiggly)%uint64(s.tune.SaucerStepTicks) {
			return
		}
		u.X += u.DX
		if u.X < SaucerMinX || u.X >= SaucerMaxX {
			*u = UFO{}
		}
	case UFOHit:
		u.Timer--
		if u.Timer <= 0 {
			*u = UFO{}
		}
	case UFONone:
		// The countdown only runs once the rack has descended below its
		// first-wave start height.
		if s.Rack.RefY <= SaucerTimerBelow {
			return
		}
		if s.saucerTimer <= 0 {
			s.saucerTimer = SaucerTimer
			if s.Rack.Alive >= SaucerMinAliens {
				s.launchUFO()
			}
		}
		s.saucerTimer--
	}
}

func (s *State) launchUFO() {
	if s.saucerFromLeft {
		s.UFO = UFO{State: UFOFlying, X: SaucerLeftStartX, DX: s.tune.SaucerSpeed}
	} else {
		s.UFO = UFO{State: UFOFlying, X: SaucerRightStart, DX: -s.tune.SaucerSpeed}
	}
	s.emit(EvUFOLaunched, 0)
}
