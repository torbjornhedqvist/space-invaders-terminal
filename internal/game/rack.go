package game

// stepRack updates the invader formation for one tick: edge detection, then
// advancing the "cursor" to the next living invader, redrawing it at its
// current position (one invader per tick, as the arcade), and moving the whole
// rack after a complete sweep.
func (s *State) stepRack() {
	r := &s.Rack
	if r.Alive == 0 {
		return
	}
	s.rackBump()

	idx := r.Cursor + 1
	for guard := 0; guard <= RackRows*RackCols+1; guard++ {
		if idx >= RackRows*RackCols {
			s.moveRef()
			idx = 0
		}
		row, col := idx/RackCols, idx%RackCols
		inv := &r.Cells[row][col]
		if inv.Alive {
			r.Cursor = idx
			inv.X = r.RefX + RackPitch*col
			inv.Y = r.RefY - RackPitch*row
			inv.Frame = r.Frame
			s.invaderErodesShields(InvaderSprites[InvaderType(row)][inv.Frame], inv.X, inv.Y)
			if inv.Y > LandingY {
				s.gameOver()
			}
			return
		}
		idx++
	}
}

// moveRef moves the reference position after a full sweep and toggles the
// animation frame. The drop is applied once.
func (s *State) moveRef() {
	r := &s.Rack
	r.RefX += r.DX
	r.RefY += r.DY
	r.DY = 0
	r.Frame ^= 1
	s.events = append(s.events, Event{Kind: EvFleetStep, N: s.fleetSteps})
	s.fleetSteps++
}

// rackBump reverses the rack and schedules a drop when a living invader
// touches the left or right edge column.
func (s *State) rackBump() {
	r := &s.Rack
	edge := EdgeLeft
	if r.MovingRight {
		edge = EdgeRight
	}
	if !s.rackTouches(edge) {
		return
	}
	r.DY = DropPixels
	if r.MovingRight {
		r.MovingRight = false
		r.DX = -StepDX
		return
	}
	r.MovingRight = true
	r.DX = StepDX
	if r.Alive == 1 {
		r.DX = LastDX
	}
}

// rackTouches reports whether any living invader covers pixel column x.
func (s *State) rackTouches(x int) bool {
	r := &s.Rack
	for row := 0; row < RackRows; row++ {
		for col := 0; col < RackCols; col++ {
			inv := r.Cells[row][col]
			if !inv.Alive {
				continue
			}
			ext := invaderExtent[InvaderType(row)][inv.Frame]
			if x >= inv.X+ext[0] && x <= inv.X+ext[1] {
				return true
			}
		}
	}
	return false
}

// invaderExtent caches the first and last set column of every invader bitmap.
var invaderExtent = func() (e [3][2][2]int) {
	for t := range InvaderSprites {
		for f := range InvaderSprites[t] {
			lo, hi := InvaderSprites[t][f].Extent()
			e[t][f] = [2]int{lo, hi}
		}
	}
	return e
}()
