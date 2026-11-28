package gfx

import "github.com/torbjornhedqvist/space-invaders-terminal/internal/game"

// Terminal size limits and HUD rows.
const (
	MinCols = 120
	MinRows = 50
	HUDRows = 2 // one text row above and one below the playfield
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

// FieldH returns the playfield height in device pixels at this tier.
func (t *Tier) FieldH() int { return game.FieldH * t.Num / t.Den }

// X maps a logical x to a device pixel.
func (t *Tier) X(x int) int { return x * t.Num / t.Den }

// Y maps a logical y to a device pixel.
func (t *Tier) Y(y int) int { return y * t.Num / t.Den }

// Tiers lists the available tiers from smallest to largest.
var Tiers = []*Tier{tierT1, tierT2, tierT3, tierT4}

// Layout describes where the playfield sits in a terminal.
type Layout struct {
	Cols, Rows int   // terminal size in cells
	Tier       *Tier // chosen tier
	OX, OY     int   // playfield origin inside the pixel area
	PixW, PixH int   // pixel area (cols x 2*(rows-HUDRows))
}

// Compute picks the largest tier that fits a terminal of cols x rows cells
// and centres the playfield. ok is false when the terminal is too small.
func Compute(cols, rows int) (l Layout, ok bool) {
	l = Layout{Cols: cols, Rows: rows, PixW: cols, PixH: 2 * (rows - HUDRows)}
	if cols < MinCols || rows < MinRows {
		return l, false
	}
	for _, t := range Tiers {
		if t.FieldW() <= l.PixW && t.FieldH() <= l.PixH {
			l.Tier = t
		}
	}
	if l.Tier == nil {
		return l, false
	}
	l.OX = (l.PixW - l.Tier.FieldW()) / 2
	l.OY = (l.PixH - l.Tier.FieldH()) / 2
	l.OY -= l.OY % 2 // keep the field aligned to whole cells vertically
	return l, true
}
