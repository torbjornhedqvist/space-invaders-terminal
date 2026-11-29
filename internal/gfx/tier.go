package gfx

import "github.com/torbjornhedqvist/space-invaders-terminal/internal/game"

// Terminal size limits and HUD rows.
const (
	MinCols = 84 // width of the smallest tier's playfield
	MinRows = 42 // the smallest tier's visible rows plus the HUD rows
	HUDRows = 3  // the input label above the playfield, score and status rows below
)

// The visible band of the logical playfield. Nothing is ever drawn outside it
// (checked by TestNothingDrawnOutsideView): the highest object is the player's
// shot bursting at the ceiling (y 32) and the lowest is the ground line
// (y 239). The arcade used the rows above for its score and below for the
// lives; here those are HUD text rows. Cropping changes only the drawing, not
// the game.
const (
	ViewTop    = 32  // first visible logical row
	ViewBottom = 240 // one past the last visible logical row
)

// Tier is one sprite-size level. Logical coordinates map to device pixels as
// px = x * Num / Den.
type Tier struct {
	Name     string
	Num, Den int
	spr      *spriteSet
}

// FieldW returns the playfield width in device pixels at this tier.
func (t *Tier) FieldW() int { return game.FieldW * t.Num / t.Den }

// FieldH returns the full logical playfield's height in device pixels.
func (t *Tier) FieldH() int { return game.FieldH * t.Num / t.Den }

// ViewH returns the height of the visible band in device pixels.
func (t *Tier) ViewH() int { return t.Y(ViewBottom) - t.Y(ViewTop) }

// FieldRows returns how many screen rows the visible band needs.
func (t *Tier) FieldRows() int { return (t.ViewH() + 1) / 2 }

// X maps a logical x to a device pixel.
func (t *Tier) X(x int) int { return x * t.Num / t.Den }

// Y maps a logical y to a device pixel.
func (t *Tier) Y(y int) int { return y * t.Num / t.Den }

// Tiers lists the available tiers from smallest to largest.
var Tiers = []*Tier{tierT1, tierT2, tierT3, tierT4}

// Layout describes where the playfield and the HUD sit in a terminal. The
// whole block (input label, playfield, score row, status row) is centred.
type Layout struct {
	Cols, Rows int   // terminal size in cells
	Tier       *Tier // chosen tier
	// OX, OY place the logical playfield in the frame: a logical (x, y) is
	// drawn at frame pixel (OX+Tier.X(x), OY+Tier.Y(y)). OY is negative: the
	// rows above ViewTop fall outside the frame.
	OX, OY     int
	PixW, PixH int // frame size in pixels (cols x 2*FieldRows)

	LabelRow  int // screen row of the input-mode label
	Row0      int // screen row of the frame's first pixel row pair
	ScoreRow  int // screen row just below the ground line
	StatusRow int // screen row below the score row
}

// GroundY is the logical y of the playfield's green ground line.
const GroundY = 239

// GroundRow returns the screen row that contains the ground line.
func (l Layout) GroundRow() int { return l.Row0 + (l.OY+l.Tier.Y(GroundY))/2 }

// Compute picks the largest tier that fits a terminal of cols x rows cells
// and centres the playfield and HUD. ok is false when the terminal is too
// small.
func Compute(cols, rows int) (l Layout, ok bool) {
	l = Layout{Cols: cols, Rows: rows}
	if cols < MinCols || rows < MinRows {
		return l, false
	}
	for _, t := range Tiers {
		if t.FieldW() <= cols && t.FieldRows()+HUDRows <= rows {
			l.Tier = t
		}
	}
	if l.Tier == nil {
		return l, false
	}
	t := l.Tier
	l.PixW, l.PixH = cols, 2*t.FieldRows()
	l.OX = (cols - t.FieldW()) / 2
	l.OY = -t.Y(ViewTop)
	l.LabelRow = (rows - t.FieldRows() - HUDRows) / 2
	l.Row0 = l.LabelRow + 1
	l.ScoreRow = l.Row0 + t.FieldRows()
	l.StatusRow = l.ScoreRow + 1
	return l, true
}
