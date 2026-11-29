package term

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
)

// Text draws a string at (x, y).
func Text(s Canvas, x, y int, str string, style tcell.Style) {
	for _, r := range str {
		s.SetContent(x, y, r, nil, style)
		x++
	}
}

// Centered draws str centred on row y of a screen cols wide.
func Centered(s Canvas, cols, y int, str string, style tcell.Style) {
	n := len([]rune(str))
	Text(s, max((cols-n)/2, 0), y, str, style)
}

// HUDLayout tells DrawHUD where the playfield is, in screen cells.
type HUDLayout struct {
	Left, Width int // columns covered by the playfield (and its green ground line)
	ScoreRow    int // row just below the ground line
	StatusRow   int // bottom row of the terminal
}

// DrawHUD draws the score row just below the playfield's ground line and the
// status row (lives and key hints) at the bottom, both within the playfield's
// width: the lives are left-aligned with the ground line, the key hint is
// right-aligned with it, and the score row is centred on it. If the hint
// does not fit next to the lives it is left out.
func DrawHUD(s Canvas, l HUDLayout, st *game.State, ascii bool) {
	base := tcell.StyleDefault
	score := fmt.Sprintf("SCORE %06d      HI-SCORE %06d      WAVE %d", st.Score, st.HiScore, st.Wave)
	Text(s, l.Left+max((l.Width-len([]rune(score)))/2, 0), l.ScoreRow, score, base.Bold(true))

	ship := "A"
	if !ascii {
		ship = "▲"
	}
	lives := "LIVES " + strings.TrimSpace(strings.Repeat(ship+" ", max(st.Lives, 0)))
	Text(s, l.Left, l.StatusRow, lives, base.Foreground(tcell.ColorGreen))
	hint := "←/→ or A/D move   SPACE fire   P pause   Q quit"
	if ascii {
		hint = "arrows or A/D move   SPACE fire   P pause   Q quit"
	}
	hw := len([]rune(hint))
	if len([]rune(lives))+2+hw <= l.Width {
		Text(s, l.Left+l.Width-hw, l.StatusRow, hint, base.Foreground(tcell.ColorGray))
	}
}

// Overlay draws a boxed multi-line message in the middle of the screen.
func Overlay(s Canvas, cols, rows int, lines ...string) {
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
