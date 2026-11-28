package game

// shieldHit reports whether bitmap b at (bx, by) touches an intact shield pixel.
func shieldHit(sh *Shield, b Bitmap, bx, by int) bool {
	for y := 0; y < b.H; y++ {
		for x := 0; x < b.W; x++ {
			if b.At(x, y) && sh.At(bx+x-sh.X, by+y-sh.Y) {
				return true
			}
		}
	}
	return false
}

// erode clears shield pixels covered by the set pixels of mask placed with its
// top-left corner at (mx, my) in playfield coordinates.
func erode(sh *Shield, mask Bitmap, mx, my int) {
	for y := 0; y < mask.H; y++ {
		for x := 0; x < mask.W; x++ {
			if mask.At(x, y) {
				sh.clear(mx+x-sh.X, my+y-sh.Y)
			}
		}
	}
}

// invaderErodesShields removes shield pixels under an invader sprite.
func (s *State) invaderErodesShields(b Bitmap, x, y int) {
	for i := range s.Shields {
		sh := &s.Shields[i]
		if x+b.W <= sh.X || x >= sh.X+22 || y+b.H <= sh.Y || y >= sh.Y+16 {
			continue
		}
		erode(sh, b, x, y)
	}
}
