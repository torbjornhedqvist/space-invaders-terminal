package app

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/audio"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/input"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/scorefile"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/term"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time      { return c.t }
func (c *clock) add(d time.Duration) { c.t = c.t.Add(d) }

func newApp(t *testing.T, cols, rows int, cfg Config) (*App, tcell.SimulationScreen, *clock) {
	t.Helper()
	scr := tcell.NewSimulationScreen("UTF-8")
	if err := scr.Init(); err != nil {
		t.Fatal(err)
	}
	scr.SetSize(cols, rows)
	t.Cleanup(scr.Fini)
	c := &clock{t: time.Unix(1000, 0)}
	a := New(scr, cfg, c.now)
	a.Render()
	return a, scr, c
}

func key(a *App, r rune)          { a.Handle(tcell.NewEventKey(tcell.KeyRune, r, 0)) }
func special(a *App, k tcell.Key) { a.Handle(tcell.NewEventKey(k, 0, 0)) }

func screenText(scr tcell.SimulationScreen) string {
	cells, w, h := scr.GetContents()
	out := make([]rune, 0, w*h)
	for _, c := range cells {
		if len(c.Runes) == 0 {
			out = append(out, ' ')
		} else {
			out = append(out, c.Runes[0])
		}
	}
	return string(out)
}

func has(scr tcell.SimulationScreen, sub string) bool {
	s := screenText(scr)
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// play advances n ticks of wall time.
func play(a *App, c *clock, n int) {
	for i := 0; i < n; i++ {
		c.add(tickDur)
		a.Advance()
	}
}

func TestTitleToPlayingAndPause(t *testing.T) {
	a, scr, c := newApp(t, 120, 50, Config{Mute: true})
	if a.Mode() != ModeTitle || !has(scr, "S P A C E") {
		t.Fatal("expected title screen")
	}
	play(a, c, 10)
	if a.State().Tick != 0 {
		t.Fatal("game must not run on the title screen")
	}
	key(a, ' ')
	if a.Mode() != ModePlaying || !a.Running() {
		t.Fatal("space should start the game")
	}
	play(a, c, 30)
	if a.State().Tick < 25 {
		t.Fatalf("only %d ticks after 30 frames", a.State().Tick)
	}
	key(a, 'p')
	tick := a.State().Tick
	play(a, c, 30)
	if a.Mode() != ModePaused || a.State().Tick != tick || !has(scr, "PAUSED") {
		t.Fatal("pause must stop the game")
	}
	key(a, 'p')
	play(a, c, 10)
	if a.Mode() != ModePlaying || a.State().Tick <= tick {
		t.Fatal("resume failed")
	}
}

func TestControlsMoveAndFire(t *testing.T) {
	a, _, c := newApp(t, 120, 50, Config{Mute: true})
	key(a, ' ')
	x0 := a.State().Player.X
	for i := 0; i < 30; i++ {
		key(a, 'd')
		play(a, c, 1)
	}
	if a.State().Player.X <= x0 {
		t.Fatal("player did not move right")
	}
	special(a, tcell.KeyLeft)
	key(a, ' ')
	play(a, c, 3)
	if a.State().Shot.State == game.ShotNone {
		t.Fatal("fire key should shoot")
	}
}

func TestQuitConfirmFlow(t *testing.T) {
	a, scr, _ := newApp(t, 120, 50, Config{Mute: true})
	key(a, ' ')
	key(a, 'q')
	if a.Mode() != ModeConfirmQuit || !has(scr, "QUIT?") {
		t.Fatal("expected confirmation")
	}
	key(a, 'n')
	if a.Mode() != ModePlaying || a.Quit() {
		t.Fatal("n should return to the game")
	}
	key(a, 'p')
	key(a, 'q')
	key(a, 'n')
	if a.Mode() != ModePaused {
		t.Fatal("should return to the paused screen")
	}
	key(a, 'q')
	key(a, 'y')
	if !a.Quit() {
		t.Fatal("y should quit")
	}
}

func TestQuitShortcuts(t *testing.T) {
	a, _, _ := newApp(t, 120, 50, Config{})
	key(a, 'q')
	if !a.Quit() {
		t.Fatal("q on the title screen quits")
	}
	b, _, _ := newApp(t, 120, 50, Config{})
	key(b, ' ')
	special(b, tcell.KeyCtrlC)
	if !b.Quit() {
		t.Fatal("Ctrl-C quits immediately")
	}
}

func TestResizeKeepsGameState(t *testing.T) {
	a, scr, c := newApp(t, 120, 50, Config{Mute: true})
	key(a, ' ')
	play(a, c, 120)
	before := *a.State()
	score, tick := before.Score, a.State().Tick

	scr.SetSize(100, 40)
	a.Handle(tcell.NewEventResize(100, 40))
	if a.Fits() || !has(scr, "TERMINAL TOO SMALL") {
		t.Fatal("expected too-small message")
	}
	play(a, c, 120)
	if a.State().Tick != tick {
		t.Fatal("game must be frozen while the terminal is too small")
	}

	scr.SetSize(200, 60)
	a.Handle(tcell.NewEventResize(200, 60))
	if !a.Fits() {
		t.Fatal("should fit again")
	}
	play(a, c, 10)
	if a.State().Tick <= tick || a.State().Score < score {
		t.Fatal("game should resume with state intact")
	}
	if a.State().Wave != 1 || a.State().Lives != before.Lives && a.State().Lives > before.Lives {
		t.Fatal("state corrupted by resize")
	}
}

func TestCatchUpIsCapped(t *testing.T) {
	a, _, c := newApp(t, 120, 50, Config{Mute: true})
	key(a, ' ')
	c.add(10 * time.Second) // simulate a long stall
	a.Advance()
	if a.State().Tick != maxCatchUp {
		t.Fatalf("ticks after stall: %d, want %d", a.State().Tick, maxCatchUp)
	}
}

func TestGameOverSavesHighScoreAndReplays(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hs")
	a, scr, c := newApp(t, 120, 50, Config{Mute: true, HighScorePath: path})
	key(a, ' ')
	a.State().Score = 1230
	a.State().HiScore = 1230
	a.State().Lives = 0
	a.State().Phase = game.PhaseDying
	a.State().Player.DeathTimer = 1
	play(a, c, 3)
	if a.Mode() != ModeGameOver || !has(scr, "GAME OVER") {
		t.Fatalf("mode=%v", a.Mode())
	}
	if scorefile.Load(path) != 1230 {
		t.Fatal("high score not saved")
	}
	key(a, ' ')
	if a.Mode() != ModePlaying || a.State().HiScore != 1230 || a.State().Score != 0 {
		t.Fatal("replay should start a fresh game that remembers the high score")
	}
	a.State().Phase = game.PhaseGameOver
	play(a, c, 1)
	key(a, 'q')
	if !a.Quit() {
		t.Fatal("q on game over quits")
	}
}

func TestHighScoreLoadedOnStart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hs")
	_ = scorefile.Save(path, 777)
	a, scr, _ := newApp(t, 120, 50, Config{HighScorePath: path})
	if a.State().HiScore != 777 || !has(scr, "HI-SCORE 000777") {
		t.Fatal("high score not shown")
	}
}

func TestRenderVariantsDoNotPanic(t *testing.T) {
	for _, cfg := range []Config{{ASCII: true}, {NoColor: true}, {ASCII: true, NoColor: true, Mute: true}} {
		a, _, c := newApp(t, 130, 52, cfg)
		key(a, ' ')
		play(a, c, 200)
		key(a, 'p')
		key(a, 'p')
	}
}

func TestExtremeSizes(t *testing.T) {
	for _, sz := range [][2]int{{1, 1}, {10, 5}, {1300, 300}} {
		a, scr, _ := newApp(t, sz[0], sz[1], Config{})
		a.Handle(tcell.NewEventResize(sz[0], sz[1]))
		key(a, ' ')
		_ = scr
	}
}

func TestRunLoopQuitsOnContextAndKey(t *testing.T) {
	a, scr, _ := newApp(t, 120, 50, Config{Mute: true})
	a2 := New(scr, Config{Mute: true}, nil) // real clock for the loop
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a2.Run(ctx); close(done) }()
	if err := scr.PostEvent(tcell.NewEventKey(tcell.KeyRune, ' ', 0)); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop on context cancel")
	}
	_ = a

	b, scr2, _ := newApp(t, 120, 50, Config{Mute: true})
	b2 := New(scr2, Config{Mute: true}, nil)
	done2 := make(chan struct{})
	go func() { b2.Run(context.Background()); close(done2) }()
	_ = scr2.PostEvent(tcell.NewEventKey(tcell.KeyRune, 'q', 0))
	select {
	case <-done2:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop on q")
	}
	_ = b
}

func TestRawKeysGiveExactMovement(t *testing.T) {
	a, _, c := newApp(t, 120, 50, Config{Mute: true})
	key(a, ' ')
	a.HandleRaw(term.RawKey{Key: input.Right, Down: true})
	// Far longer than the timed hold window, with no repeat events.
	play(a, c, 60)
	moved := a.State().Player.X - PlayerStart
	if moved < 55 {
		t.Fatalf("player moved only %d px in 60 ticks while the key was held", moved)
	}
	a.HandleRaw(term.RawKey{Key: input.Right, Down: false})
	x := a.State().Player.X
	play(a, c, 30)
	if a.State().Player.X != x {
		t.Fatal("player kept moving after the key was released")
	}
}

// PlayerStart is where the cannon starts.
const PlayerStart = game.PlayerMinX

type fakeSnd struct {
	alive   bool
	played  []string
	ufo     bool
	silence int
}

func (f *fakeSnd) Alive() bool      { return f.alive }
func (f *fakeSnd) Trigger(n string) { f.played = append(f.played, n) }
func (f *fakeSnd) SetUFO(on bool)   { f.ufo = on }
func (f *fakeSnd) Silence()         { f.silence++; f.ufo = false }

func TestEffectMapping(t *testing.T) {
	cases := map[game.EventKind]string{
		game.EvPlayerShot: audio.Shot, game.EvInvaderKilled: audio.InvaderKilled,
		game.EvPlayerHit: audio.PlayerKilled, game.EvUFOKilled: audio.UFOHit, game.EvExtraLife: audio.ExtraLife,
	}
	for k, want := range cases {
		if got, ok := effectFor(game.Event{Kind: k}); !ok || got != want {
			t.Errorf("kind %v -> %q", k, got)
		}
	}
	if got, _ := effectFor(game.Event{Kind: game.EvFleetStep, N: 5}); got != audio.March1 {
		t.Errorf("step 5 -> %q", got)
	}
	for _, k := range []game.EventKind{game.EvUFOLaunched, game.EvWaveCleared, game.EvInvaded, game.EvGameOver} {
		if _, ok := effectFor(game.Event{Kind: k}); ok {
			t.Errorf("kind %v should be silent", k)
		}
	}
}

func TestSoundPlaysInsteadOfBell(t *testing.T) {
	snd := &fakeSnd{alive: true}
	a, _, c := newApp(t, 120, 50, Config{Sound: snd})
	key(a, ' ')
	key(a, ' ') // fire
	play(a, c, 140)
	got := map[string]bool{}
	for _, n := range snd.played {
		got[n] = true
	}
	if !got[audio.Shot] || !got[audio.March0] || !got[audio.March1] {
		t.Fatalf("played %v", snd.played)
	}
}

func TestSoundSilencedOutsidePlayAndUFOFollowsState(t *testing.T) {
	snd := &fakeSnd{alive: true}
	a, scr, c := newApp(t, 120, 50, Config{Sound: snd})
	if snd.silence != 0 {
		t.Fatal("nothing should be silenced yet")
	}
	key(a, ' ')
	a.State().UFO = game.UFO{State: game.UFOFlying, X: 100, DX: 0}
	play(a, c, 3)
	if !snd.ufo {
		t.Fatal("UFO loop should follow the flying ship")
	}
	key(a, 'p')
	if snd.ufo || snd.silence == 0 {
		t.Fatal("pause must silence")
	}
	key(a, 'p')
	play(a, c, 3)
	if !snd.ufo {
		t.Fatal("UFO warble should resume with the game")
	}
	n := snd.silence
	scr.SetSize(100, 40)
	a.Handle(tcell.NewEventResize(100, 40))
	if snd.silence == n || snd.ufo {
		t.Fatal("too-small terminal must silence")
	}
	a.State().UFO = game.UFO{}
	a.State().Phase = game.PhaseGameOver
	scr.SetSize(120, 50)
	a.Handle(tcell.NewEventResize(120, 50))
	play(a, c, 3)
	if snd.ufo {
		t.Fatal("no warble after the ship is gone")
	}
}

func TestDeadSoundFallsBackToBell(t *testing.T) {
	snd := &fakeSnd{alive: false}
	a, scr, c := newApp(t, 120, 50, Config{Sound: snd, SoundHint: "no sound: install pulseaudio-utils"})
	if !has(scr, "no sound: install pulseaudio-utils") {
		t.Fatal("hint missing on the title screen")
	}
	key(a, ' ')
	play(a, c, 120)
	if len(snd.played) != 0 {
		t.Fatalf("dead sounder was used: %v", snd.played)
	}
}

func TestTitleSoundStatus(t *testing.T) {
	_, scr, _ := newApp(t, 120, 50, Config{Sound: &fakeSnd{alive: true}})
	if !has(scr, "sound on") {
		t.Fatal("expected 'sound on'")
	}
	_, scr2, _ := newApp(t, 120, 50, Config{Mute: true})
	if !has(scr2, "sound off (--mute)") {
		t.Fatal("expected mute status")
	}
	_, scr3, _ := newApp(t, 120, 50, Config{})
	if !has(scr3, "sound off") {
		t.Fatal("expected plain off status")
	}
}

func TestGameOverDoesNotCutTheFinalExplosion(t *testing.T) {
	snd := &fakeSnd{alive: true}
	a, _, c := newApp(t, 120, 50, Config{Sound: snd, Mute: false})
	key(a, ' ')
	play(a, c, 2)
	before := snd.silence
	a.State().Lives = 0
	a.State().Phase = game.PhaseDying
	a.State().Player.DeathTimer = 1
	play(a, c, 3)
	if a.Mode() != ModeGameOver {
		t.Fatal("expected game over")
	}
	if snd.silence != before {
		t.Fatal("game over must not silence the explosion")
	}
}

func TestHUDShowsExactWhenTerminalConfirmsKeys(t *testing.T) {
	_, scr, _ := newApp(t, 120, 50, Config{Mute: true, KeysExact: func() bool { return true }})
	if !has(scr, "input: exact") {
		t.Fatal("HUD should report exact input as soon as the terminal confirms it")
	}
	_, scr2, _ := newApp(t, 120, 50, Config{Mute: true})
	if !has(scr2, "input: timed") {
		t.Fatal("HUD should report timed input by default")
	}
}

// After Run has returned, events must still be drained until the screen is
// finalised; otherwise tcell's input goroutine blocks on a full queue and
// Screen.Fini hangs (found by the robustness pass: SIGTERM after key mashing
// left the terminal in raw mode).
func TestEventsAreDrainedAfterRunReturns(t *testing.T) {
	scr := tcell.NewSimulationScreen("UTF-8")
	if err := scr.Init(); err != nil {
		t.Fatal(err)
	}
	scr.SetSize(120, 50)
	a := New(scr, Config{Mute: true}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	<-done
	// PostEventWait (deprecated for real use, fine in a test) blocks while the
	// queue is full, like tcell's input
	// goroutine does. It only gets through 2000 events if something drains.
	posted := make(chan struct{})
	go func() {
		for i := 0; i < 2000; i++ {
			scr.PostEventWait(tcell.NewEventKey(tcell.KeyRune, 'x', 0))
		}
		close(posted)
	}()
	select {
	case <-posted:
	case <-time.After(3 * time.Second):
		t.Fatal("events are not drained after Run returned: tcell's input loop would block")
	}
	fini := make(chan struct{})
	go func() { scr.Fini(); close(fini) }()
	select {
	case <-fini:
	case <-time.After(2 * time.Second):
		t.Fatal("Fini hung")
	}
}

// The score row sits just below the green ground line and the status row at
// the bottom, both within the playfield's columns; the input label is
// right-aligned with the playfield. Checked in every sprite tier.
func TestHUDFollowsPlayfieldInEveryTier(t *testing.T) {
	for _, sz := range [][2]int{{84, 42}, {120, 50}, {200, 60}, {112, 55}, {170, 100}, {230, 135}} {
		a, scr, _ := newApp(t, sz[0], sz[1], Config{Mute: true})
		key(a, ' ') // play, so no overlay covers the rows
		l := a.layout
		left, right := l.OX, l.OX+l.Tier.FieldW()
		cells, w, _ := scr.GetContents()
		row := func(y int) []rune {
			out := make([]rune, w)
			for x := 0; x < w; x++ {
				c := cells[y*w+x]
				out[x] = ' '
				if len(c.Runes) > 0 {
					out[x] = c.Runes[0]
				}
			}
			return out
		}
		ground, score, status := row(l.GroundRow()), row(l.GroundRow()+1), row(l.GroundRow()+2)
		// Label, playfield, score and status form one block centred vertically.
		if l.LabelRow != l.Row0-1 || l.StatusRow != l.GroundRow()+2 {
			t.Errorf("%v: rows label %d field %d ground %d status %d not consecutive", sz, l.LabelRow, l.Row0, l.GroundRow(), l.StatusRow)
		}
		if above, below := l.LabelRow, sz[1]-1-l.StatusRow; above-below > 1 || below-above > 1 {
			t.Errorf("%v: block not centred: %d rows above, %d below", sz, above, below)
		}
		if !strings.Contains(string(score), "HI-SCORE") {
			t.Errorf("%v %s: score row is not just below the ground line: %q", sz, l.Tier.Name, string(score))
		}
		if !strings.ContainsRune(string(ground), '▄') && !strings.ContainsRune(string(ground), '▀') {
			t.Errorf("%v: row %d is not the ground line", sz, l.GroundRow())
		}
		if !strings.Contains(string(status), "LIVES") || !strings.Contains(string(status), "quit") {
			t.Errorf("%v: status row %q", sz, string(status))
		}
		for _, r := range [][]rune{score, status} {
			for x, c := range r {
				if c != ' ' && (x < left || x >= right) {
					t.Errorf("%v %s: HUD text at column %d, outside the playfield [%d,%d)", sz, l.Tier.Name, x, left, right)
					break
				}
			}
		}
		top := string(row(l.LabelRow))
		if !strings.HasSuffix(strings.TrimRight(top, " "), "input: timed") || len([]rune(strings.TrimRight(top, " "))) != right {
			t.Errorf("%v: input label must end at the playfield's right edge (column %d): %q", sz, right-1, strings.TrimRight(top, " "))
		}
		if strings.Contains(top, "SCORE") {
			t.Errorf("%v: score must not be on the label row", sz)
		}
	}
}

// shotSpeedOf fires a shot in a copy-free way and returns how far it moves in
// one tick. It changes the state, so call it on a game that is thrown away.
func shotSpeedOf(s *game.State) int {
	s.Step(game.Input{Fire: true})
	y0 := s.Shot.Y
	s.Step(game.Input{})
	return y0 - s.Shot.Y
}

func TestZeroTuningMeansOriginalSpeeds(t *testing.T) {
	// Arrange
	a, _, _ := newApp(t, 120, 50, Config{Mute: true})

	// Act / Assert
	if got := shotSpeedOf(a.State()); got != game.ShotSpeed {
		t.Errorf("shot speed %d, want the original %d", got, game.ShotSpeed)
	}
}

func TestTuningReachesEveryGame(t *testing.T) {
	// Arrange
	tune := game.DefaultTuning()
	tune.ShotSpeed = 6
	path := filepath.Join(t.TempDir(), "hs")
	a, _, c := newApp(t, 120, 50, Config{Mute: true, HighScorePath: path, Tuning: tune})

	// Act / Assert: the game made at start-up (title screen)
	if got := shotSpeedOf(a.State()); got != 6 {
		t.Errorf("title game: shot speed %d, want 6", got)
	}
	// The game started with the space bar.
	key(a, ' ')
	if got := shotSpeedOf(a.State()); got != 6 {
		t.Errorf("first game: shot speed %d, want 6", got)
	}
	// A second game after game over (the restart path).
	a.State().Lives = 0
	a.State().Phase = game.PhaseDying
	a.State().Player.DeathTimer = 1
	play(a, c, 3)
	if a.Mode() != ModeGameOver {
		t.Fatalf("mode=%v, want game over", a.Mode())
	}
	key(a, ' ')
	if a.Mode() != ModePlaying {
		t.Fatalf("mode=%v, want playing", a.Mode())
	}
	if got := shotSpeedOf(a.State()); got != 6 {
		t.Errorf("second game: shot speed %d, want 6", got)
	}
}
