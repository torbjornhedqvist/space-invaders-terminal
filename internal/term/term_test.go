package term

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/gfx"
)

func sim(t *testing.T, w, h int) tcell.SimulationScreen {
	t.Helper()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(w, h)
	t.Cleanup(s.Fini)
	return s
}

func cellRune(s tcell.SimulationScreen, x, y int) rune {
	cells, w, _ := s.GetContents()
	c := cells[y*w+x]
	if len(c.Runes) == 0 {
		return ' '
	}
	return c.Runes[0]
}

func TestCellChoices(t *testing.T) {
	a, b := gfx.RGB(1, 2, 3), gfx.RGB(4, 5, 6)
	cases := []struct {
		top, bot gfx.Color
		ascii    bool
		want     rune
	}{
		{a, gfx.None, false, '▀'}, {gfx.None, a, false, '▄'}, {a, a, false, '█'}, {a, b, false, '▀'},
		{a, gfx.None, true, '"'}, {gfx.None, a, true, ','}, {a, b, true, '#'},
	}
	for _, c := range cases {
		if r, _ := cell(c.top, c.bot, c.ascii); r != c.want {
			t.Errorf("cell(%v,%v,ascii=%v)=%q want %q", c.top, c.bot, c.ascii, r, c.want)
		}
	}
	_, st := cell(a, b, false)
	fg, bg, _ := st.Decompose()
	if fg == tcell.ColorDefault || bg == tcell.ColorDefault {
		t.Error("differing pixels need both fg and bg")
	}
}

func TestDrawFrame(t *testing.T) {
	s := sim(t, 10, 6)
	f := gfx.NewFrame(10, 4)
	f.Set(2, 0, gfx.RGB(255, 0, 0))
	f.Set(3, 3, gfx.RGB(0, 255, 0))
	f.Set(4, 0, gfx.RGB(9, 9, 9))
	f.Set(4, 1, gfx.RGB(9, 9, 9))
	DrawFrame(s, f, 1, false)
	s.Show()
	if cellRune(s, 2, 1) != '▀' || cellRune(s, 3, 2) != '▄' || cellRune(s, 4, 1) != '█' || cellRune(s, 0, 1) != ' ' {
		t.Fatal("unexpected cells")
	}
}

func TestDecode(t *testing.T) {
	cases := []struct {
		ev   *tcell.EventKey
		want Action
	}{
		{tcell.NewEventKey(tcell.KeyLeft, 0, 0), ActLeft},
		{tcell.NewEventKey(tcell.KeyRight, 0, 0), ActRight},
		{tcell.NewEventKey(tcell.KeyUp, 0, 0), ActFire},
		{tcell.NewEventKey(tcell.KeyCtrlC, 0, 0), ActForce},
		{tcell.NewEventKey(tcell.KeyEscape, 0, 0), ActDeny},
		{tcell.NewEventKey(tcell.KeyEnter, 0, 0), ActStart},
		{tcell.NewEventKey(tcell.KeyRune, 'a', 0), ActLeft},
		{tcell.NewEventKey(tcell.KeyRune, 'D', 0), ActRight},
		{tcell.NewEventKey(tcell.KeyRune, 'w', 0), ActFire},
		{tcell.NewEventKey(tcell.KeyRune, ' ', 0), ActStart},
		{tcell.NewEventKey(tcell.KeyRune, 'p', 0), ActPause},
		{tcell.NewEventKey(tcell.KeyRune, 'q', 0), ActQuit},
		{tcell.NewEventKey(tcell.KeyRune, 'y', 0), ActConfirm},
		{tcell.NewEventKey(tcell.KeyRune, 'n', 0), ActDeny},
		{tcell.NewEventKey(tcell.KeyRune, 'z', 0), ActNone},
		{tcell.NewEventKey(tcell.KeyF5, 0, 0), ActNone},
	}
	for _, c := range cases {
		if got := Decode(c.ev); got != c.want {
			t.Errorf("%v/%q: %v want %v", c.ev.Key(), c.ev.Rune(), got, c.want)
		}
	}
}

func TestUTF8Locale(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	if !UTF8Locale(env(map[string]string{"LANG": "en_US.UTF-8"})) || !UTF8Locale(env(map[string]string{"LC_ALL": "C.utf8"})) {
		t.Error("utf-8 not detected")
	}
	if UTF8Locale(env(map[string]string{"LANG": "C"})) || UTF8Locale(env(nil)) {
		t.Error("non-utf-8 detected as utf-8")
	}
	if UTF8Locale(env(map[string]string{"LC_ALL": "C", "LANG": "en_US.UTF-8"})) {
		t.Error("LC_ALL must take precedence")
	}
}

func TestNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if !NoColor() {
		t.Error("NO_COLOR=1")
	}
	t.Setenv("NO_COLOR", "")
	if NoColor() {
		t.Error("empty NO_COLOR must not count")
	}
}

func screenRow(s tcell.SimulationScreen, y, w int) string {
	out := ""
	for x := 0; x < w; x++ {
		out += string(cellRune(s, x, y))
	}
	return out
}

func TestHUDAndOverlay(t *testing.T) {
	s := sim(t, 120, 50)
	st := game.New(500)
	l := HUDLayout{Left: 18, Width: 84, ScoreRow: 46, StatusRow: 49}
	DrawHUD(s, l, st, false)
	Overlay(s, 120, 50, "TITLE", "", "line two")
	s.Show()
	score, status := []rune(screenRow(s, 46, 120)), []rune(screenRow(s, 49, 120))
	if !contains(string(score), "HI-SCORE 000500") || !contains(string(status), "LIVES") || !contains(string(status), "pause") {
		t.Fatalf("HUD rows wrong:\n%q\n%q", string(score), string(status))
	}
	// Everything stays within the playfield columns [18, 102).
	for _, row := range [][]rune{score, status} {
		for x, r := range row {
			if r != ' ' && (x < l.Left || x >= l.Left+l.Width) {
				t.Fatalf("HUD text outside the playfield at column %d: %q", x, string(row))
			}
		}
	}
	if status[l.Left] != 'L' || status[l.Left+l.Width-1] != 't' {
		t.Fatalf("lives must start at the left edge and the hint end at the right edge: %q", string(status))
	}
	// The score row is centred on the playfield.
	first := strings.IndexFunc(string(score), func(r rune) bool { return r != ' ' })
	last := strings.LastIndexFunc(string(score), func(r rune) bool { return r != ' ' })
	if d := (first - l.Left) - (l.Left + l.Width - 1 - last); d < -1 || d > 1 {
		t.Fatalf("score row not centred: margins differ by %d", d)
	}
	if !contains(screenRow(s, 24, 120)+screenRow(s, 25, 120)+screenRow(s, 23, 120), "line two") {
		t.Fatal("overlay text missing")
	}
	DrawHUD(s, l, st, true) // ascii variant must not panic
	Centered(s, 5, 3, "a much too long string", tcell.StyleDefault)
}

// When the playfield is too narrow for lives and hint together, the hint is
// left out so the two never overlap.
func TestHUDDropsHintWhenNarrow(t *testing.T) {
	s := sim(t, 40, 10)
	DrawHUD(s, HUDLayout{Left: 0, Width: 30, ScoreRow: 7, StatusRow: 9}, game.New(0), false)
	s.Show()
	row := screenRow(s, 9, 40)
	if !contains(row, "LIVES") || contains(row, "pause") {
		t.Fatalf("status row %q", row)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestBuffer(t *testing.T) {
	var b Buffer
	b.Resize(4, 2)
	if w, h := b.Size(); w != 4 || h != 2 {
		t.Fatalf("size %dx%d", w, h)
	}
	st := tcell.StyleDefault.Bold(true)
	b.SetContent(1, 1, 'x', nil, st)
	b.SetContent(-1, 0, 'y', nil, st) // ignored
	b.SetContent(4, 0, 'y', nil, st)  // ignored
	if r, s := b.At(1, 1); r != 'x' || s != st {
		t.Fatalf("At(1,1) = %q", r)
	}
	if r, _ := b.At(9, 9); r != ' ' {
		t.Fatal("outside must read as blank")
	}
	scr := sim(t, 4, 2)
	b.Flush(scr)
	scr.Show()
	if cellRune(scr, 1, 1) != 'x' || cellRune(scr, 0, 0) != ' ' {
		t.Fatal("flush did not copy the cells")
	}
	b.Clear()
	if r, _ := b.At(1, 1); r != ' ' {
		t.Fatal("clear failed")
	}
	b.Resize(1<<20, -3)
	if w, h := b.Size(); w != MaxBufferDim || h != 0 {
		t.Fatalf("clamp: %dx%d", w, h)
	}
}

type countCanvas struct{ n int }

func (c *countCanvas) SetContent(int, int, rune, []rune, tcell.Style) { c.n++ }

func TestBufferFlushesOnlyChanges(t *testing.T) {
	var b Buffer
	b.Resize(10, 5)
	c := &countCanvas{}
	b.Flush(c)
	if c.n != 50 {
		t.Fatalf("first flush wrote %d cells, want all 50", c.n)
	}
	c.n = 0
	b.Clear()
	b.SetContent(3, 2, 'x', nil, tcell.StyleDefault)
	b.Flush(c)
	if c.n != 1 {
		t.Fatalf("flush after one change wrote %d cells", c.n)
	}
	c.n = 0
	b.Clear()
	b.SetContent(3, 2, 'x', nil, tcell.StyleDefault)
	b.Flush(c)
	if c.n != 0 {
		t.Fatalf("identical frame wrote %d cells", c.n)
	}
	b.Invalidate()
	b.Flush(c)
	if c.n != 50 {
		t.Fatalf("after Invalidate wrote %d cells", c.n)
	}
}
