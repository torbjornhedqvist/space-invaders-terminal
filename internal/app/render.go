package app

import (
	"github.com/gdamore/tcell/v2"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/gfx"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/term"
)

// Render draws the current screen.
func (a *App) Render() {
	cols, rows := a.scr.Size()
	if cw, ch := a.canvas.Size(); cw != min(cols, term.MaxBufferDim) || ch != min(rows, term.MaxBufferDim) {
		a.canvas.Resize(cols, rows)
	}
	a.canvas.Clear()
	defer func() {
		a.canvas.Flush(a.scr)
		a.scr.Show()
	}()
	scr := &a.canvas // everything below draws off-screen

	if !a.fits {
		term.Overlay(scr, cols, rows,
			"TERMINAL TOO SMALL",
			"need "+dims(gfx.MinCols, gfx.MinRows)+", have "+dims(cols, rows),
			"enlarge the window to continue",
		)
		return
	}

	a.frame.Clear()
	gfx.Render(a.frame, a.state, a.layout.Tier, a.layout.OX, a.layout.OY)
	if a.cfg.NoColor {
		a.frame.ToMono()
	}
	term.DrawFrame(scr, a.frame, a.layout.Row0, a.cfg.ASCII)
	l := a.layout
	term.DrawHUD(scr, term.HUDLayout{
		Left:      l.OX,
		Width:     l.Tier.FieldW(),
		ScoreRow:  l.ScoreRow,
		StatusRow: l.StatusRow,
	}, a.state, a.cfg.ASCII)
	mode := "input: timed"
	if a.keys.Exact() || (a.cfg.KeysExact != nil && a.cfg.KeysExact()) {
		mode = "input: exact"
	}
	right := l.OX + l.Tier.FieldW() // input label right-aligned with the playfield
	term.Text(scr, max(right-len(mode), 0), l.LabelRow, mode, tcell.StyleDefault.Foreground(tcell.ColorGray))

	switch a.mode {
	case ModeTitle:
		a.drawTitle(cols, rows)
	case ModePaused:
		term.Overlay(scr, cols, rows, "PAUSED", "", "P or SPACE to resume", "Q to quit")
	case ModeConfirmQuit:
		term.Overlay(scr, cols, rows, "QUIT?", "", "Y = quit    N = keep playing")
	case ModeGameOver:
		term.Overlay(scr, cols, rows,
			"GAME OVER", "",
			"score "+num(a.state.Score)+"   high "+num(a.state.HiScore), "",
			"SPACE to play again    Q to quit")
	}
	if a.mode == ModePlaying && a.state.UFO.State == game.UFOHit {
		a.drawUFOScore(cols)
	}
}

func (a *App) drawTitle(cols, rows int) {
	term.Overlay(&a.canvas, cols, rows,
		"S P A C E   I N V A D E R S", "",
		"MYSTERY SHIP   = 50 - 300", "",
		"SQUID          = 30", "CRAB           = 20", "OCTOPUS        = 10", "",
		"SPACE to start    Q to quit", "",
		"move: arrows or A/D   fire: SPACE   pause: P", "",
		a.soundStatus(),
	)
}

// drawUFOScore prints the points of a destroyed mystery ship near the top.
func (a *App) drawUFOScore(cols int) {
	t := a.layout.Tier
	x := a.layout.OX + t.X(a.state.UFO.X)
	row := a.layout.Row0 + (a.layout.OY+t.Y(game.SaucerY))/2 + 2
	term.Text(&a.canvas, min(x, cols-4), row, num(a.state.UFO.Score), tcell.StyleDefault.Foreground(tcell.ColorRed).Bold(true))
}
