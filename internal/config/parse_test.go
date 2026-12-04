package config

import (
	"strconv"
	"strings"
	"testing"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
)

// Limits the design fixes; the table must not drift from them.
const (
	maxShotSpeed = 6
	maxBombSpeed = 6
)

func TestParse(t *testing.T) {
	def := game.DefaultTuning()
	with := func(f func(*game.Tuning)) game.Tuning {
		t := game.DefaultTuning()
		f(&t)
		return t
	}
	tests := []struct {
		name  string
		yaml  string
		want  game.Tuning
		warns []string // exact Warning.String() values
	}{
		{"empty", "", def, nil},
		{"only comments", "# nothing\n# here\n", def, nil},
		{"document marker only", "---\n", def, nil},
		{"null document", "~\n", def, nil},
		{"one key", "bombs:\n  speed: 3\n", with(func(t *game.Tuning) { t.BombSpeed = 3 }), nil},
		{"all keys", "player: {speed: 2}\nplayer_shot: {speed: 5}\nbombs: {speed: 2, speed_fast: 3, step_ticks: 6}\n" +
			"invaders: {step_pixels: 3, last_step_pixels: 4, drop_pixels: 10}\nsaucer: {speed: 3, step_ticks: 5}\n",
			game.Tuning{PlayerSpeed: 2, ShotSpeed: 5, BombSpeed: 2, BombSpeedFast: 3, BombStepTicks: 6,
				InvaderStep: 3, InvaderLastStep: 4, InvaderDrop: 10, SaucerSpeed: 3, SaucerStepTicks: 5}, nil},
		{"lower and upper bounds", "bombs:\n  step_ticks: 3\n  speed: 6\n",
			with(func(t *game.Tuning) { t.BombStepTicks = 3; t.BombSpeed = 6 }), nil},
		{"empty group", "bombs:\n", def, nil},
		{"hex integer", "bombs:\n  speed: 0x3\n", with(func(t *game.Tuning) { t.BombSpeed = 3 }), nil},

		{"below range", "bombs:\n  step_ticks: 2\n", def,
			[]string{"c.yaml:2: bombs.step_ticks: 2 is outside 3-12, using default 4"}},
		{"above range", "player_shot:\n  speed: 7\n", def,
			[]string{"c.yaml:2: player_shot.speed: 7 is outside 1-6, using default 4"}},
		{"zero", "player:\n  speed: 0\n", def,
			[]string{"c.yaml:2: player.speed: 0 is outside 1-4, using default 1"}},
		{"negative", "saucer:\n  speed: -1\n", def,
			[]string{"c.yaml:2: saucer.speed: -1 is outside 1-4, using default 2"}},
		{"string", "bombs:\n  speed: fast\n", def,
			[]string{`c.yaml:2: bombs.speed: "fast" is not an integer, using default 4`}},
		{"float", "bombs:\n  speed: 2.5\n", def,
			[]string{`c.yaml:2: bombs.speed: "2.5" is not an integer, using default 4`}},
		{"bool", "bombs:\n  speed: true\n", def,
			[]string{`c.yaml:2: bombs.speed: "true" is not an integer, using default 4`}},
		{"null value", "bombs:\n  speed:\n", def,
			[]string{"c.yaml:2: bombs.speed: an empty value is not an integer, using default 4"}},
		{"list value", "bombs:\n  speed: [1, 2]\n", def,
			[]string{"c.yaml:2: bombs.speed: a list is not an integer, using default 4"}},
		{"mapping value", "bombs:\n  speed: {a: 1}\n", def,
			[]string{"c.yaml:2: bombs.speed: a mapping is not an integer, using default 4"}},
		{"alias value", "x: &a 3\nbombs:\n  speed: *a\n", def,
			[]string{`c.yaml:1: unknown key "x" (ignored)`, "c.yaml:3: bombs.speed: an alias is not an integer, using default 4"}},
		{"huge hex integer", "bombs:\n  speed: 0xFFFFFFFFFFFFFFFFFF\n", def,
			[]string{`c.yaml:2: bombs.speed: "0xFFFFFFFFFFFFFFFFFF" is not an integer, using default 4`}},
		{"huge integer", "bombs:\n  speed: 99999999999999999999\n", def,
			[]string{`c.yaml:2: bombs.speed: "99999999999999999999" is not an integer, using default 4`}},
		{"unknown key", "bombs:\n  spead: 4\n", def,
			[]string{`c.yaml:2: unknown key "bombs.spead" (ignored)`}},
		{"unknown group", "bomb:\n  speed: 4\n", def,
			[]string{`c.yaml:1: unknown key "bomb" (ignored)`}},
		{"group is a scalar", "bombs: 4\n", def,
			[]string{`c.yaml:1: bombs: must contain keys such as "speed: 4" (ignored)`}},
		{"group is a list", "bombs:\n  - 4\n", def,
			[]string{`c.yaml:2: bombs: must contain keys such as "speed: 4" (ignored)`}},
		{"key is a mapping", "bombs:\n  ? {a: 1}\n  : 4\n", def,
			[]string{"c.yaml:2: bombs: key must be plain text (ignored)"}},
		{"group name is a mapping", "? {a: 1}\n: {speed: 1}\n", def,
			[]string{"c.yaml:1: group name must be plain text (ignored)"}},
		{"valid keys survive bad ones", "bombs:\n  speed: 9\n  step_ticks: 5\nsaucer:\n  speed: 1\n",
			with(func(t *game.Tuning) { t.BombStepTicks = 5; t.SaucerSpeed = 1 }),
			[]string{"c.yaml:2: bombs.speed: 9 is outside 1-6, using default 4"}},
		{"duplicate key keeps last valid", "bombs:\n  speed: 3\n  speed: 2\n", with(func(t *game.Tuning) { t.BombSpeed = 2 }),
			[]string{"c.yaml:3: bombs.speed: key given more than once, the last valid value is used"}},
		{"duplicate then invalid", "bombs:\n  speed: 3\n  speed: 99\n", with(func(t *game.Tuning) { t.BombSpeed = 3 }),
			[]string{
				"c.yaml:3: bombs.speed: key given more than once, the last valid value is used",
				"c.yaml:3: bombs.speed: 99 is outside 1-6, keeping 3"}},
		{"duplicate group", "bombs:\n  speed: 3\nbombs:\n  step_ticks: 5\n",
			with(func(t *game.Tuning) { t.BombSpeed = 3; t.BombStepTicks = 5 }),
			[]string{"c.yaml:3: bombs: group given more than once, the last valid value of each key is used"}},
		{"control characters are quoted", "bombs:\n  speed: \"\\e[31mred\"\n", def,
			[]string{`c.yaml:2: bombs.speed: "\x1b[31mred" is not an integer, using default 4`}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Act
			got, warns := parse([]byte(tc.yaml), "c.yaml")

			// Assert
			if got != tc.want {
				t.Errorf("tuning = %+v, want %+v", got, tc.want)
			}
			var strs []string
			for _, w := range warns {
				strs = append(strs, w.String())
			}
			if strings.Join(strs, "\n") != strings.Join(tc.warns, "\n") {
				t.Errorf("warnings:\n got %q\nwant %q", strs, tc.warns)
			}
		})
	}
}

// TestParseWholeFileIgnored covers the files that are rejected as a whole.
func TestParseWholeFileIgnored(t *testing.T) {
	tests := []struct{ name, yaml, contains string }{
		{"syntax error", "bombs: [1\nspeed: 3\n", "not valid YAML"},
		{"tab indentation", "bombs:\n\tspeed: 3\n", "not valid YAML"},
		{"root is a list", "- 1\n- 2\n", "must contain groups"},
		{"root is a scalar", "hello\n", "must contain groups"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Act: a valid key before the problem must not be applied either
			got, warns := parse([]byte(tc.yaml), "c.yaml")

			// Assert
			if got != game.DefaultTuning() {
				t.Errorf("tuning = %+v, want the defaults", got)
			}
			if len(warns) != 1 || !strings.Contains(warns[0].String(), tc.contains) ||
				!strings.Contains(warns[0].String(), "using the default speeds") {
				t.Errorf("warnings = %v, want one containing %q", warns, tc.contains)
			}
		})
	}
}

func TestParseSyntaxErrorHasLine(t *testing.T) {
	// Act
	_, warns := parse([]byte("a: 1\nbombs: [1\n"), "c.yaml")

	// Assert
	if len(warns) != 1 || warns[0].Line == 0 {
		t.Fatalf("warnings = %+v, want one with a line number", warns)
	}
	if !strings.HasPrefix(warns[0].String(), "c.yaml:") {
		t.Errorf("String() = %q, want the file and line first", warns[0].String())
	}
}

func TestWarningString(t *testing.T) {
	tests := []struct {
		w    Warning
		want string
	}{
		{Warning{File: "f", Line: 3, Key: "a.b", Msg: "m"}, "f:3: a.b: m"},
		{Warning{File: "f", Line: 3, Msg: "m"}, "f:3: m"},
		{Warning{File: "f", Msg: "m"}, "f: m"},
	}
	for _, tc := range tests {
		if got := tc.w.String(); got != tc.want {
			t.Errorf("String() = %q, want %q", got, tc.want)
		}
	}
}

// TestTableIntegrity keeps the table consistent with the game and the design.
func TestTableIntegrity(t *testing.T) {
	def := game.DefaultTuning()
	seen := map[string]bool{}
	for _, p := range params {
		name := p.Name()
		if seen[name] {
			t.Errorf("%s listed twice", name)
		}
		seen[name] = true
		if got := *p.field(&def); got != p.Def {
			t.Errorf("%s: table default %d, game default %d", name, p.Def, got)
		}
		if p.Def < p.Min || p.Def > p.Max {
			t.Errorf("%s: default %d outside %d-%d", name, p.Def, p.Min, p.Max)
		}
		if p.Min < 1 {
			t.Errorf("%s: minimum %d would freeze or reverse the object", name, p.Min)
		}
	}
	if len(params) != 10 {
		t.Errorf("table has %d keys, the design lists 10", len(params))
	}
	// Every field of the tuning is covered by exactly one key.
	var probe game.Tuning
	for i, p := range params {
		*p.field(&probe) = 100 + i
	}
	for _, v := range []int{probe.PlayerSpeed, probe.ShotSpeed, probe.BombSpeed, probe.BombSpeedFast, probe.BombStepTicks,
		probe.InvaderStep, probe.InvaderLastStep, probe.InvaderDrop, probe.SaucerSpeed, probe.SaucerStepTicks} {
		if v < 100 {
			t.Errorf("a Tuning field is not reachable through the table: %+v", probe)
			break
		}
	}
}

func TestTableLimits(t *testing.T) {
	want := map[string][2]int{
		"player.speed": {1, 4}, "player_shot.speed": {1, maxShotSpeed},
		"bombs.speed": {1, maxBombSpeed}, "bombs.speed_fast": {1, maxBombSpeed}, "bombs.step_ticks": {3, 12},
		"invaders.step_pixels": {1, 4}, "invaders.last_step_pixels": {1, 6}, "invaders.drop_pixels": {1, 16},
		"saucer.speed": {1, 4}, "saucer.step_ticks": {1, 12},
	}
	for _, p := range params {
		if w, ok := want[p.Name()]; !ok || w != [2]int{p.Min, p.Max} {
			t.Errorf("%s: range %d-%d, design says %v", p.Name(), p.Min, p.Max, w)
		}
	}
}

// TestEveryKeyChangesItsField sets each key to its maximum through YAML and
// checks that exactly that one value changes.
func TestEveryKeyChangesItsField(t *testing.T) {
	for _, p := range params {
		t.Run(p.Name(), func(t *testing.T) {
			// Arrange
			src := p.Group + ":\n  " + p.Key + ": " + itoa(p.Max) + "\n"

			// Act
			got, warns := parse([]byte(src), "c.yaml")

			// Assert
			if len(warns) != 0 {
				t.Fatalf("unexpected warnings %v", warns)
			}
			want := game.DefaultTuning()
			*p.field(&want) = p.Max
			if got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

// TestExtremesPlay runs the game at the table's own extremes, so the table
// and the game's safety tests cannot disagree.
func TestExtremesPlay(t *testing.T) {
	for _, useMax := range []bool{false, true} {
		var tune game.Tuning
		for _, p := range params {
			v := p.Min
			if useMax {
				v = p.Max
			}
			*p.field(&tune) = v
		}
		s := game.NewWithTuning(0, tune)
		for i := 0; i < 5000 && s.Phase != game.PhaseGameOver; i++ {
			s.Step(game.Input{Right: i%200 < 100, Left: i%200 >= 100, Fire: true})
		}
		if s.Tick == 0 {
			t.Fatal("game did not run")
		}
	}
}

func itoa(n int) string { return strconv.Itoa(n) }
