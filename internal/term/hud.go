package term

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
)

// Text draws a string at (x, y).
func Text(s tcell.Screen, x, y int, str string, style tcell.Style) {
	for _, r := range str {
		s.SetContent(x, y, r, nil, style)
		x++
	}
}

// Centered draws str centred on row y of a screen cols wide.
func Centered(s tcell.Screen, cols, y int, str string, style tcell.Style) {
	n := len([]rune(str))
	Text(s, max((cols-n)/2, 0), y, str, style)
}

// DrawHUD draws the score row at the top (row 0) and the status row at the
// bottom (row rows-1).
func DrawHUD(s tcell.Screen, cols, rows int, st *game.State, ascii bool) {
	base := tcell.StyleDefault
	top := fmt.Sprintf("SCORE %06d      HI-SCORE %06d      WAVE %d", st.Score, st.HiScore, st.Wave)
	Centered(s, cols, 0, top, base.Bold(true))
	ship := "A"
	if !ascii {
		ship = "▲"
	}
	lives := "LIVES " + strings.TrimSpace(strings.Repeat(ship+" ", max(st.Lives, 0)))
	Text(s, 2, rows-1, lives, base.Foreground(tcell.ColorGreen))
	hint := "←/→ or A/D move   SPACE fire   P pause   Q quit"
	if ascii {
		hint = "arrows or A/D move   SPACE fire   P pause   Q quit"
	}
	Text(s, max(cols-len([]rune(hint))-2, 0), rows-1, hint, base.Foreground(tcell.ColorGray))
}

// Overlay draws a boxed multi-line message in the middle of the screen.
func Overlay(s tcell.Screen, cols, rows int, lines ...string) {
	w := 0
	for _, l := range lines {
		w = max(w, len([]rune(l)))
	}
	w += 4
	h := len(lines) + 2
	x0, y0 := max((cols-w)/2, 0), max((rows-h)/2, 0)
	box := tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorWhite)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			s.SetContent(x0+x, y0+y, ' ', nil, box)
		}
	}
	for i, l := range lines {
		Text(s, x0+2, y0+1+i, l, box.Bold(i == 0))
	}
}
