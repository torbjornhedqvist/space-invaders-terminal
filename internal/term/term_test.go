package term

import (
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

func TestHUDAndOverlay(t *testing.T) {
	s := sim(t, 120, 50)
	st := game.New(500)
	DrawHUD(s, 120, 50, st, false)
	Overlay(s, 120, 50, "TITLE", "", "line two")
	s.Show()
	row := func(y int) string {
		out := ""
		for x := 0; x < 120; x++ {
			out += string(cellRune(s, x, y))
		}
		return out
	}
	if !contains(row(0), "HI-SCORE 000500") || !contains(row(49), "LIVES") || !contains(row(49), "pause") {
		t.Fatalf("HUD rows wrong:\n%q\n%q", row(0), row(49))
	}
	found := false
	for y := 0; y < 50; y++ {
		if contains(row(y), "line two") {
			found = true
		}
	}
	if !found {
		t.Fatal("overlay text missing")
	}
	DrawHUD(s, 120, 50, st, true) // ascii variant must not panic
	Centered(s, 5, 3, "a much too long string", tcell.StyleDefault)
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
