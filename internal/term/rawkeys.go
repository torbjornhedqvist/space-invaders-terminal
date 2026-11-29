package term

import (
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/gdamore/tcell/v2"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/input"
)

// RawKey is a physical key transition reported by terminals that implement the
// kitty keyboard protocol (kitty, WezTerm, foot, Alacritty, Windows Terminal
// including under WSL, ...). Other terminals never produce these; the game then
// falls back to auto-repeat timing.
type RawKey struct {
	Key  input.Key
	Down bool
}

// Kitty keyboard protocol flags we request: 1 disambiguate escape codes,
// 2 report event types (press/repeat/release), 8 report all keys as escape
// codes (so plain letters and space get release events too).
const (
	kittyFlags   = 1 | 2 | 8
	kittyEnable  = "\x1b[>11u\x1b[?u" // push flags, then query them
	kittyDisable = "\x1b[<u"          // pop our entry
)

// Kitty key event types.
const (
	evPress   = 1
	evRepeat  = 2
	evRelease = 3
)

// arrowKeys maps the final byte of an arrow-key CSI sequence to a control.
var arrowKeys = map[byte]input.Key{'D': input.Left, 'C': input.Right, 'A': input.Fire}

// codepointKeys maps unshifted key codepoints to controls.
var codepointKeys = map[int]input.Key{
	'a': input.Left, 'd': input.Right, 'w': input.Fire, ' ': input.Fire,
}

// maxPending bounds how much of an unfinished escape sequence is held back.
const maxPending = 64

// kittyFilter observes the terminal input stream. It reports key transitions,
// consumes the protocol's repeat and release events and the reply to our flag
// query, and passes everything else through byte for byte so tcell sees what it
// would normally see (key presses keep their ordinary encoding).
type kittyFilter struct {
	pending []byte
	state   int         // 0 idle, 1 after ESC, 2 inside CSI
	active  atomic.Bool // the terminal confirmed the kitty keyboard protocol
	emit    func(RawKey)
}

// Filter processes b and returns the bytes to hand to tcell.
func (f *kittyFilter) Filter(b []byte) []byte {
	out := make([]byte, 0, len(b))
	for _, c := range b {
		switch f.state {
		case 0:
			if c == 0x1b {
				f.pending = append(f.pending[:0], c)
				f.state = 1
			} else {
				out = append(out, c)
			}
		case 1:
			switch c {
			case '[':
				f.pending = append(f.pending, c)
				f.state = 2
			case 0x1b:
				out = append(out, 0x1b) // previous ESC was a lone one
			default:
				out = append(out, f.pending...)
				out = append(out, c)
				f.pending, f.state = f.pending[:0], 0
			}
		case 2:
			f.pending = append(f.pending, c)
			switch {
			case c >= 0x20 && c <= 0x3f: // parameter and intermediate bytes
				if len(f.pending) > maxPending {
					out = append(out, f.pending...)
					f.pending, f.state = f.pending[:0], 0
				}
			case c >= 0x40 && c <= 0x7e: // final byte: sequence complete
				if f.handle(f.pending) {
					out = append(out, f.pending...)
				}
				f.pending, f.state = f.pending[:0], 0
			default: // not a CSI sequence after all
				out = append(out, f.pending...)
				f.pending, f.state = f.pending[:0], 0
			}
		}
	}
	// Without kitty support a lone ESC (the Escape key) must reach tcell now;
	// with it, Escape arrives as a complete CSI sequence, so holding is safe.
	if !f.active.Load() && len(f.pending) > 0 {
		out = append(out, f.pending...)
		f.pending, f.state = f.pending[:0], 0
	}
	return out
}

// handle inspects one complete CSI sequence (ESC [ ... final). It returns
// whether the sequence should be forwarded to tcell.
func (f *kittyFilter) handle(seq []byte) bool {
	body := string(seq[2 : len(seq)-1])
	final := seq[len(seq)-1]

	// Reply to our flag query: ESC [ ? flags u.
	if final == 'u' && strings.HasPrefix(body, "?") {
		f.active.Store(true)
		return false
	}
	if strings.ContainsAny(body, "?<=>") {
		return true
	}

	fields := strings.Split(body, ";")
	var key input.Key
	var mapped bool
	switch {
	case final == 'u':
		cp, _ := strconv.Atoi(strings.SplitN(fields[0], ":", 2)[0])
		key, mapped = codepointKeys[cp]
	default:
		key, mapped = arrowKeys[final]
		if mapped && len(fields) > 0 && fields[0] != "" && fields[0] != "1" {
			mapped = false // e.g. a function-key sequence, not a plain arrow
		}
	}

	event := evPress
	if len(fields) > 1 {
		if sub := strings.Split(fields[1], ":"); len(sub) > 1 {
			if n, err := strconv.Atoi(sub[1]); err == nil {
				event = n
			}
		}
	}
	// Only report transitions once the terminal has confirmed the protocol:
	// without it a press never gets a matching release.
	if mapped && f.active.Load() {
		f.emit(RawKey{Key: key, Down: event != evRelease})
	}
	// Presses are forwarded unchanged; repeats and releases are consumed so
	// tcell does not turn them into extra key presses.
	return event == evPress
}

// teeTty wraps a tcell.Tty, filtering what tcell reads.
type teeTty struct {
	tcell.Tty
	filter kittyFilter
	bypass atomic.Bool // set if the filter ever failed: pass input through untouched
}

// safeFilter runs the filter. It runs on tcell's input goroutine, where a
// panic would end the program without restoring the terminal, so a failure
// switches filtering off for good and the bytes pass through unchanged (the
// game then falls back to timed input).
func (t *teeTty) safeFilter(b []byte) (out []byte) {
	defer func() {
		if recover() != nil {
			t.bypass.Store(true)
			t.filter.active.Store(false)
			out = b
		}
	}()
	return t.filter.Filter(b)
}

// asciiOnly removes every byte >= 0x80 from b, in place.
//
// tcell v2.13.10 loops forever on invalid input: when its decoder meets a byte
// that is invalid in the locale's encoding (any stray non-UTF-8 byte in a
// UTF-8 locale), it consumes nothing and retries the same byte, so input stops
// and Screen.Fini never returns. The game has no text entry and every control
// it uses is ASCII, so dropping non-ASCII bytes loses nothing and makes that
// impossible in any locale.
func asciiOnly(b []byte) []byte {
	out := b[:0]
	for _, c := range b {
		if c < 0x80 {
			out = append(out, c)
		}
	}
	return out
}

// Read implements io.Reader.
func (t *teeTty) Read(p []byte) (int, error) {
	for {
		n, err := t.Tty.Read(p)
		if n > 0 && t.bypass.Load() {
			if out := asciiOnly(p[:n]); len(out) > 0 || err != nil {
				return len(out), err
			}
			continue
		}
		if n > 0 {
			out := asciiOnly(t.safeFilter(p[:n]))
			if len(out) > 0 {
				return copy(p, out), err
			}
			if err == nil {
				continue // everything was consumed or held back
			}
		}
		return 0, err
	}
}

// Keys controls enhanced keyboard reporting on a screen.
type Keys struct {
	tty *teeTty
}

// Enable asks the terminal for key press/repeat/release events. Call after
// the screen is initialised. Terminals without support ignore the request.
func (k *Keys) Enable() { _, _ = k.tty.Write([]byte(kittyEnable)) }

// Disable restores the keyboard mode. Call before the screen is finalised.
func (k *Keys) Disable() { _, _ = k.tty.Write([]byte(kittyDisable)) }

// Supported reports whether the terminal answered the kitty keyboard query,
// i.e. whether exact key press/release tracking is available.
func (k *Keys) Supported() bool { return k.tty.filter.active.Load() }

// NewScreen opens the terminal. The returned channel carries raw key
// transitions (nothing arrives on terminals without kitty keyboard support).
func NewScreen() (tcell.Screen, *Keys, <-chan RawKey, error) {
	tty, err := tcell.NewDevTty()
	if err != nil {
		return nil, nil, nil, err
	}
	ch := make(chan RawKey, 256)
	tee := &teeTty{Tty: tty}
	tee.filter.emit = func(k RawKey) { ch <- k }
	scr, err := tcell.NewTerminfoScreenFromTty(tee)
	if err != nil {
		return nil, nil, nil, err
	}
	return scr, &Keys{tty: tee}, ch, nil
}
