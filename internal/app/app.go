// Package app wires the game, graphics, terminal and input together: the
// screen state machine and the main loop.
package app

import (
	"context"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/bell"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/gfx"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/input"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/scorefile"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/term"
)

// Mode is the current screen.
type Mode int

// Screens.
const (
	ModeTitle Mode = iota
	ModePlaying
	ModePaused
	ModeConfirmQuit
	ModeGameOver
)

// Config holds the command-line options.
type Config struct {
	ASCII         bool
	NoColor       bool
	Mute          bool
	HighScorePath string // "" disables persistence
	// RawKeys carries real key transitions from terminals that report them
	// (may be nil).
	RawKeys <-chan term.RawKey
	// KeysExact reports whether the terminal confirmed exact key reporting
	// (may be nil).
	KeysExact func() bool
	// Sound plays the effects; nil means no audio (the bell is used instead).
	Sound Sounder
	// SoundHint is shown on the title screen when no audio player was found.
	SoundHint string
	// Tuning holds the game speeds. The zero value means the original speeds.
	Tuning game.Tuning
}

const (
	tickDur     = time.Second / game.TicksPerSecond
	maxCatchUp  = 5
	renderEvery = 2 // ticks per render (about 30 fps)
)

// App is the application state. All methods run on a single goroutine.
type App struct {
	cfg    Config
	scr    tcell.Screen
	now    func() time.Time
	keys   input.Tracker
	bell   *bell.Bell
	snd    Sounder
	state  *game.State
	hi     int
	mode   Mode
	before Mode // mode to return to from ConfirmQuit
	layout gfx.Layout
	fits   bool
	frame  *gfx.Frame
	canvas term.Buffer // off-screen frame, see term.Buffer
	quit   bool

	last     time.Time // time of the last processed tick boundary
	sinceRen int
}

// New creates an App on an initialised screen. now may be nil.
func New(scr tcell.Screen, cfg Config, now func() time.Time) *App {
	if now == nil {
		now = time.Now
	}
	if cfg.Tuning == (game.Tuning{}) {
		cfg.Tuning = game.DefaultTuning()
	}
	a := &App{cfg: cfg, scr: scr, now: now, mode: ModeTitle}
	a.bell = bell.New(scr, cfg.Mute, now)
	a.snd = cfg.Sound
	a.hi = scorefile.Load(cfg.HighScorePath)
	a.state = game.NewWithTuning(a.hi, a.cfg.Tuning)
	a.resize()
	return a
}

// Mode returns the current screen (for tests).
func (a *App) Mode() Mode { return a.mode }

// State returns the game state (for tests).
func (a *App) State() *game.State { return a.state }

// Fits reports whether the terminal is large enough.
func (a *App) Fits() bool { return a.fits }

// Quit reports whether the user asked to exit.
func (a *App) Quit() bool { return a.quit }

// Running reports whether game ticks should be advancing.
func (a *App) Running() bool { return a.mode == ModePlaying && a.fits }

func (a *App) resize() {
	cols, rows := a.scr.Size()
	a.layout, a.fits = gfx.Compute(cols, rows)
	a.frame = gfx.NewFrame(a.layout.PixW, a.layout.PixH)
	a.canvas.Resize(cols, rows)
}

// HandleRaw records a real key transition.
func (a *App) HandleRaw(k term.RawKey) {
	a.keys.Raw(k.Key, k.Down, a.now())
}

// Handle processes one terminal event.
func (a *App) Handle(ev tcell.Event) {
	switch ev := ev.(type) {
	case *tcell.EventResize:
		a.resize()
		a.scr.Sync()
		a.canvas.Invalidate()
		a.last = a.now()
	case *tcell.EventKey:
		a.handleKey(term.Decode(ev))
	}
	a.syncSound()
	a.Render()
}

func (a *App) handleKey(act term.Action) {
	if act == term.ActForce {
		a.finish()
		a.quit = true
		return
	}
	switch a.mode {
	case ModeTitle:
		switch act {
		case term.ActStart:
			a.newGame()
		case term.ActQuit, term.ActDeny:
			a.quit = true
		}
	case ModePlaying:
		now := a.now()
		switch act {
		case term.ActLeft:
			a.keys.Press(input.Left, now)
		case term.ActRight:
			a.keys.Press(input.Right, now)
		case term.ActFire, term.ActStart:
			a.keys.Press(input.Fire, now)
		case term.ActPause:
			a.mode = ModePaused
			a.keys.Reset()
		case term.ActQuit:
			a.before, a.mode = ModePlaying, ModeConfirmQuit
			a.keys.Reset()
		}
	case ModePaused:
		switch act {
		case term.ActPause, term.ActStart:
			a.mode = ModePlaying
			a.last = a.now()
		case term.ActQuit:
			a.before, a.mode = ModePaused, ModeConfirmQuit
		}
	case ModeConfirmQuit:
		switch act {
		case term.ActConfirm, term.ActQuit:
			a.finish()
			a.quit = true
		case term.ActDeny:
			a.mode = a.before
			a.last = a.now()
		}
	case ModeGameOver:
		switch act {
		case term.ActStart:
			a.newGame()
		case term.ActQuit, term.ActDeny:
			a.quit = true
		}
	}
}

func (a *App) newGame() {
	a.state = game.NewWithTuning(a.hi, a.cfg.Tuning)
	a.keys.Reset()
	a.mode = ModePlaying
	a.last = a.now()
	a.sinceRen = 0
}

// finish stores a new high score if the current game beat it.
func (a *App) finish() {
	if a.state.HiScore > a.hi {
		a.hi = a.state.HiScore
		if a.cfg.HighScorePath != "" {
			_ = scorefile.Save(a.cfg.HighScorePath, a.hi)
		}
	}
}

// Advance runs the game ticks owed since the last call (at most maxCatchUp)
// and renders every second tick. It does nothing unless Running.
func (a *App) Advance() {
	if !a.Running() {
		return
	}
	now := a.now()
	if a.last.IsZero() {
		a.last = now
	}
	owed := int(now.Sub(a.last) / tickDur)
	if owed > maxCatchUp {
		owed = maxCatchUp
		a.last = now.Add(-tickDur * maxCatchUp)
	}
	for i := 0; i < owed; i++ {
		a.last = a.last.Add(tickDur)
		a.tick(a.last)
		if a.mode != ModePlaying {
			break
		}
	}
	if owed > 0 {
		a.syncSound()
		a.sinceRen += owed
		if a.sinceRen >= renderEvery || a.mode != ModePlaying {
			a.sinceRen = 0
			a.Render()
		}
	}
}

func (a *App) tick(at time.Time) {
	evs := a.state.Step(a.keys.State(at))
	a.notify(evs)
	if a.state.Phase == game.PhaseGameOver {
		a.finish()
		a.mode = ModeGameOver
	}
}

// Run is the main loop. It returns when the user quits or ctx is cancelled.
func (a *App) Run(ctx context.Context) {
	events := make(chan tcell.Event, 16)
	done := make(chan struct{})
	defer close(done)
	// The forwarder keeps polling after Run has returned, dropping events,
	// until the screen is finalised (PollEvent then returns nil). tcell's input
	// goroutine blocks once its event queue is full, and while it is blocked
	// Screen.Fini never returns, so the terminal would not be restored if keys
	// were still arriving when the game stopped.
	go func() {
		for {
			ev := a.scr.PollEvent()
			if ev == nil {
				return
			}
			select {
			case events <- ev:
			case <-done:
			}
		}
	}()

	var ticker *time.Ticker
	var tickC <-chan time.Time
	sync := func() {
		if a.Running() && ticker == nil {
			a.last = a.now()
			ticker = time.NewTicker(tickDur)
			tickC = ticker.C
		} else if !a.Running() && ticker != nil {
			ticker.Stop()
			ticker, tickC = nil, nil
		}
	}
	defer func() {
		if ticker != nil {
			ticker.Stop()
		}
	}()

	a.Render()
	for !a.quit {
		sync()
		select {
		case <-ctx.Done():
			a.finish()
			return
		case ev := <-events:
			a.Handle(ev)
		case k := <-a.cfg.RawKeys:
			a.HandleRaw(k)
		case <-tickC:
			a.Advance()
		}
	}
}
