package gfx

// Colours, loosely after the arcade's cellophane overlay.
var (
	colInvader = RGB(235, 235, 235)
	colGreen   = RGB(70, 230, 70)
	colRed     = RGB(240, 70, 70)
	colBomb    = RGB(240, 220, 80)
	colShot    = RGB(255, 255, 255)
	colBurst   = RGB(255, 200, 80)
)

// Mono is the colour used for every pixel when colour is disabled.
var Mono = RGB(230, 230, 230)

// ToMono converts every pixel of the frame to the single monochrome colour.
func (f *Frame) ToMono() {
	for i, c := range f.Px {
		if c != None {
			f.Px[i] = Mono
		}
	}
}
