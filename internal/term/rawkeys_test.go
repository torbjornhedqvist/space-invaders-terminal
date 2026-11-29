package term

import (
	"errors"
	"testing"

	"github.com/gdamore/tcell/v2"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/input"
)

// run feeds chunks through a fresh filter and returns the forwarded bytes and
// the emitted key transitions.
func run(active bool, chunks ...string) (string, []RawKey) {
	var got []RawKey
	f := kittyFilter{emit: func(k RawKey) { got = append(got, k) }}
	f.active.Store(active)
	out := ""
	for _, c := range chunks {
		out += string(f.Filter([]byte(c)))
	}
	return out, got
}

// Sequences captured from Windows Terminal under WSL.
func TestRealWindowsTerminalCapture(t *testing.T) {
	out, keys := run(false,
		"\x1b[?11u",
		"\x1b[D",
		"\x1b[1;1:2D", "\x1b[1;1:2D", "\x1b[1;1:2D",
		"\x1b[1;1:3D",
		"\x1b[97u", "\x1b[97;1:3u",
		"\x1b[113u", "\x1b[113;1:3u",
	)
	if out != "\x1b[D\x1b[97u\x1b[113u" {
		t.Fatalf("forwarded %q", out)
	}
	want := []RawKey{
		{input.Left, true},
		{input.Left, true}, {input.Left, true}, {input.Left, true},
		{input.Left, false},
		{input.Left, true}, {input.Left, false},
	}
	if len(keys) != len(want) {
		t.Fatalf("got %+v", keys)
	}
	for i := range want {
		if keys[i] != want[i] {
			t.Errorf("event %d: %+v want %+v", i, keys[i], want[i])
		}
	}
}

func TestKeyMapping(t *testing.T) {
	cases := map[string]input.Key{
		"\x1b[C": input.Right, "\x1b[D": input.Left, "\x1b[A": input.Fire,
		"\x1b[100u": input.Right, "\x1b[97u": input.Left, "\x1b[119u": input.Fire, "\x1b[32u": input.Fire,
		"\x1b[1;2C":  input.Right, // with Shift
		"\x1b[97;2u": input.Left,
	}
	for seq, want := range cases {
		out, keys := run(true, seq)
		if out != seq || len(keys) != 1 || keys[0].Key != want || !keys[0].Down {
			t.Errorf("%q: out=%q keys=%+v want %v", seq, out, keys, want)
		}
	}
}

func TestUnmappedAndOtherSequencesPassThrough(t *testing.T) {
	for _, seq := range []string{
		"hello", "\x1b[B", "\x1b[1;5C" + "", "\x1b[13u", "\x1b[27u", "\x1b[99;5u", "\x1b[3~",
		"\x1b[<0;10;5M", "\x1b[200~paste\x1b[201~", "\x1bOA", "\x1b[113u",
	} {
		out, _ := run(true, seq)
		if seq == "\x1b[1;5C" { // ctrl+right is an arrow with a modifier: still tracked as a press
			continue
		}
		if out != seq {
			t.Errorf("%q altered to %q", seq, out)
		}
	}
	// Repeats and releases of unmapped keys are consumed, not forwarded.
	if out, keys := run(true, "\x1b[112;1:3u", "\x1b[112;1:2u"); out != "" || len(keys) != 0 {
		t.Errorf("out=%q keys=%v", out, keys)
	}
}

func TestSplitSequencesAcrossReads(t *testing.T) {
	out, keys := run(true, "\x1b", "[1;1", ":3", "D", "x")
	if out != "x" || len(keys) != 1 || keys[0].Down || keys[0].Key != input.Left {
		t.Fatalf("out=%q keys=%+v", out, keys)
	}
}

func TestLoneEscapeIsNotHeldWithoutKitty(t *testing.T) {
	out, _ := run(false, "\x1b")
	if out != "\x1b" {
		t.Fatalf("lone ESC held back: %q", out)
	}
	// With kitty active a partial sequence is held until completed.
	f := kittyFilter{emit: func(RawKey) {}}
	f.active.Store(true)
	if got := f.Filter([]byte("\x1b[")); len(got) != 0 {
		t.Fatalf("partial sequence leaked: %q", got)
	}
}

func TestMalformedAndOverlongInput(t *testing.T) {
	long := "\x1b[" + string(make([]byte, 0))
	for i := 0; i < 200; i++ {
		long += "1"
	}
	out, _ := run(true, long+"u", "\x1b\x1b[D", "\x1b[\x01", "\x1bq")
	if out == "" {
		t.Fatal("malformed input must still be forwarded")
	}
	// Garbage event type must not panic.
	run(true, "\x1b[97;1:xu", "\x1b[;;;u", "\x1b[u", "\x1b[1;:3D")
}

type fakeTty struct {
	tcell.Tty
	reads [][]byte
	err   error
	wrote []byte
}

func (f *fakeTty) Read(p []byte) (int, error) {
	if len(f.reads) == 0 {
		return 0, f.err
	}
	n := copy(p, f.reads[0])
	f.reads = f.reads[1:]
	return n, nil
}

func (f *fakeTty) Write(p []byte) (int, error) { f.wrote = append(f.wrote, p...); return len(p), nil }

func TestTeeTtyReadFiltersAndSkipsEmptyReads(t *testing.T) {
	var got []RawKey
	ft := &fakeTty{reads: [][]byte{[]byte("\x1b[1;1:3D"), []byte("ab")}, err: errors.New("eof")}
	tee := &teeTty{Tty: ft}
	tee.filter.emit = func(k RawKey) { got = append(got, k) }
	tee.filter.active.Store(true) // the terminal confirmed the protocol earlier
	buf := make([]byte, 32)
	n, err := tee.Read(buf)
	if err != nil || string(buf[:n]) != "ab" {
		t.Fatalf("n=%d %q err=%v", n, buf[:n], err)
	}
	if len(got) != 1 || got[0].Down {
		t.Fatalf("release not reported: %+v", got)
	}
	if _, err := tee.Read(buf); err == nil {
		t.Fatal("error must be passed through")
	}
}

func TestKeysEnableDisable(t *testing.T) {
	ft := &fakeTty{}
	k := &Keys{tty: &teeTty{Tty: ft}}
	k.Enable()
	k.Disable()
	if string(ft.wrote) != kittyEnable+kittyDisable {
		t.Fatalf("wrote %q", ft.wrote)
	}
}

// Without the terminal's confirmation, presses must not be reported: a legacy
// terminal never sends the matching release, so the key would stick.
func TestNoTransitionsBeforeProtocolConfirmed(t *testing.T) {
	out, keys := run(false, "\x1b[D", "\x1b[100u", "\x1bOD")
	if len(keys) != 0 {
		t.Fatalf("emitted %+v without a kitty reply", keys)
	}
	if out != "\x1b[D\x1b[100u\x1bOD" {
		t.Fatalf("input altered: %q", out)
	}
	// The reply switches reporting on for everything that follows.
	_, keys = run(false, "\x1b[?11u", "\x1b[D")
	if len(keys) != 1 || !keys[0].Down {
		t.Fatalf("after reply: %+v", keys)
	}
}

func TestKeysSupported(t *testing.T) {
	tee := &teeTty{Tty: &fakeTty{}}
	tee.filter.emit = func(RawKey) {}
	k := &Keys{tty: tee}
	if k.Supported() {
		t.Fatal("not supported before the reply")
	}
	tee.filter.Filter([]byte("\x1b[?11u"))
	if !k.Supported() {
		t.Fatal("supported after the reply")
	}
}

// A panic in the filter (it runs on tcell's input goroutine) must not crash
// the program: input passes through unchanged from then on.
func TestFilterPanicFallsBackToPassThrough(t *testing.T) {
	seq := "\x1b[1;1:3D"
	ft := &fakeTty{reads: [][]byte{[]byte(seq), []byte("\x1b[1;1:3D")}}
	tee := &teeTty{Tty: ft}
	tee.filter.active.Store(true)
	tee.filter.emit = func(RawKey) { panic("boom") }
	buf := make([]byte, 32)
	n, err := tee.Read(buf)
	if err != nil || string(buf[:n]) != seq {
		t.Fatalf("after panic got %q err=%v, want the raw bytes", buf[:n], err)
	}
	if !tee.bypass.Load() || tee.filter.active.Load() {
		t.Fatal("filter should be bypassed and exact mode off")
	}
	n, _ = tee.Read(buf)
	if string(buf[:n]) != seq {
		t.Fatalf("bypass read %q", buf[:n])
	}
}

// tcell v2.13.10 spins forever on a byte that is invalid in the locale's
// encoding (found by the robustness pass with "\xcbI"), so non-ASCII bytes
// never reach it.
func TestNonASCIIBytesAreDropped(t *testing.T) {
	ft := &fakeTty{reads: [][]byte{[]byte("\xcbI\x80\xc3\xa9p\xff")}}
	tee := &teeTty{Tty: ft}
	tee.filter.emit = func(RawKey) {}
	buf := make([]byte, 32)
	n, err := tee.Read(buf)
	if err != nil || string(buf[:n]) != "Ip" {
		t.Fatalf("got %q err=%v, want \"Ip\"", buf[:n], err)
	}
	// Also in bypass mode, and a read that is all non-ASCII is skipped.
	ft2 := &fakeTty{reads: [][]byte{[]byte("\xcb\xcb"), []byte("a\x80b")}}
	tee2 := &teeTty{Tty: ft2}
	tee2.bypass.Store(true)
	n, err = tee2.Read(buf)
	if err != nil || string(buf[:n]) != "ab" {
		t.Fatalf("bypass: got %q err=%v", buf[:n], err)
	}
}
