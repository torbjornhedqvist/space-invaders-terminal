// Package term is the only package that talks to tcell: it converts frames to
// cells, draws text and translates key events.
package term

import (
	"github.com/gdamore/tcell/v2"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/gfx"
)

func toColor(c gfx.Color) tcell.Color {
	r, g, b := c.Components()
	return tcell.NewRGBColor(int32(r), int32(g), int32(b))
}

// DrawFrame writes f to the screen starting at cell row row0. Each cell shows
// two vertically stacked pixels using half-block characters, or plain ASCII
// when ascii is true. tcell only sends the cells that changed.
func DrawFrame(s tcell.Screen, f *gfx.Frame, row0 int, ascii bool) {
	for cy := 0; cy < f.H/2; cy++ {
		for cx := 0; cx < f.W; cx++ {
			top, bot := f.At(cx, 2*cy), f.At(cx, 2*cy+1)
			if top == gfx.None && bot == gfx.None {
				continue
			}
			r, style := cell(top, bot, ascii)
			s.SetContent(cx, row0+cy, r, nil, style)
		}
	}
}

// cell picks the character and style for a pair of stacked pixels.
func cell(top, bot gfx.Color, ascii bool) (rune, tcell.Style) {
	style := tcell.StyleDefault
	if ascii {
		switch {
		case top != gfx.None && bot != gfx.None:
			return '#', style.Foreground(toColor(top))
		case top != gfx.None:
			return '"', style.Foreground(toColor(top))
		default:
			return ',', style.Foreground(toColor(bot))
		}
	}
	switch {
	case top != gfx.None && bot == gfx.None:
		return '▀', style.Foreground(toColor(top))
	case top == gfx.None:
		return '▄', style.Foreground(toColor(bot))
	case top == bot:
		return '█', style.Foreground(toColor(top))
	}
	return '▀', style.Foreground(toColor(top)).Background(toColor(bot))
}
