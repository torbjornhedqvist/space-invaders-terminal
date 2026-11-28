package game

// Bitmap is a small 1-bit image in logical pixels. It is used both for
// pixel-accurate collision and as the source of truth for sprite shapes.
type Bitmap struct {
	W, H int
	px   []bool
}

// NewBitmap builds a bitmap from rows of text where '#' is a set pixel.
// All rows must have the same length.
func NewBitmap(rows ...string) Bitmap {
	h := len(rows)
	if h == 0 {
		return Bitmap{}
	}
	w := len(rows[0])
	b := Bitmap{W: w, H: h, px: make([]bool, w*h)}
	for y, r := range rows {
		if len(r) != w {
			panic("game: ragged bitmap rows")
		}
		for x := 0; x < w; x++ {
			b.px[y*w+x] = r[x] == '#'
		}
	}
	return b
}

// At reports whether the pixel at (x, y) is set. Out of range is false.
func (b Bitmap) At(x, y int) bool {
	if x < 0 || y < 0 || x >= b.W || y >= b.H {
		return false
	}
	return b.px[y*b.W+x]
}

// Extent returns the first and last set column, or (0, -1) when empty.
func (b Bitmap) Extent() (minX, maxX int) {
	minX, maxX = b.W, -1
	for y := 0; y < b.H; y++ {
		for x := 0; x < b.W; x++ {
			if b.px[y*b.W+x] {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
			}
		}
	}
	if maxX < 0 {
		return 0, -1
	}
	return minX, maxX
}

// Overlaps reports whether any set pixel of a (placed at ax, ay) coincides
// with a set pixel of b (placed at bx, by).
func Overlaps(a Bitmap, ax, ay int, b Bitmap, bx, by int) bool {
	x0, x1 := max(ax, bx), min(ax+a.W, bx+b.W)
	y0, y1 := max(ay, by), min(ay+a.H, by+b.H)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if a.At(x-ax, y-ay) && b.At(x-bx, y-by) {
				return true
			}
		}
	}
	return false
}
