// Package gfx turns game state into a pixel buffer. It knows nothing about
// terminals; package term converts a Frame into cells.
package gfx

// Color is a packed 24-bit colour with a presence bit; the zero value is
// "nothing drawn" (background).
type Color uint32

// None is the absence of a pixel.
const None Color = 0

// RGB builds an opaque colour.
func RGB(r, g, b uint8) Color {
	return 1<<24 | Color(r)<<16 | Color(g)<<8 | Color(b)
}

// Components returns the red, green and blue values.
func (c Color) Components() (r, g, b uint8) {
	return uint8(c >> 16), uint8(c >> 8), uint8(c)
}

// Frame is a rectangular pixel buffer. Writes outside it are ignored.
type Frame struct {
	W, H int
	Px   []Color
}

// MaxFrameDim bounds each side of a frame so absurd terminal sizes cannot
// cause huge allocations.
const MaxFrameDim = 1024

// NewFrame allocates a frame, clamping each side to [0, MaxFrameDim].
func NewFrame(w, h int) *Frame {
	w = min(max(w, 0), MaxFrameDim)
	h = min(max(h, 0), MaxFrameDim)
	return &Frame{W: w, H: h, Px: make([]Color, w*h)}
}

// Clear blanks the frame.
func (f *Frame) Clear() {
	clear(f.Px)
}

// Set writes a pixel if it is inside the frame.
func (f *Frame) Set(x, y int, c Color) {
	if x < 0 || y < 0 || x >= f.W || y >= f.H {
		return
	}
	f.Px[y*f.W+x] = c
}

// At reads a pixel; outside the frame it returns None.
func (f *Frame) At(x, y int) Color {
	if x < 0 || y < 0 || x >= f.W || y >= f.H {
		return None
	}
	return f.Px[y*f.W+x]
}

// Sprite is a small pixel pattern ('#' = set).
type Sprite []string

// W returns the sprite width.
func (s Sprite) W() int {
	if len(s) == 0 {
		return 0
	}
	return len(s[0])
}

// Blit draws the sprite with its top-left at (x, y).
func (f *Frame) Blit(s Sprite, x, y int, c Color) {
	for dy, row := range s {
		for dx := 0; dx < len(row); dx++ {
			if row[dx] == '#' {
				f.Set(x+dx, y+dy, c)
			}
		}
	}
}
