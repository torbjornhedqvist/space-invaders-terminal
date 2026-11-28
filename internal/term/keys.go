package term

import "github.com/gdamore/tcell/v2"

// Action is a user intent decoded from a key event.
type Action int

// Actions.
const (
	ActNone Action = iota
	ActLeft
	ActRight
	ActFire
	ActPause
	ActQuit    // q: asks for confirmation during play
	ActForce   // Ctrl-C: quit immediately
	ActConfirm // y, enter or space on prompts
	ActDeny    // n or escape on prompts
	ActStart   // space or enter on title and game-over screens
)

// Decode maps a key event to an Action. Unknown keys give ActNone.
func Decode(ev *tcell.EventKey) Action {
	switch ev.Key() {
	case tcell.KeyLeft:
		return ActLeft
	case tcell.KeyRight:
		return ActRight
	case tcell.KeyUp:
		return ActFire
	case tcell.KeyCtrlC:
		return ActForce
	case tcell.KeyEscape:
		return ActDeny
	case tcell.KeyEnter:
		return ActStart
	case tcell.KeyRune:
		switch ev.Rune() {
		case 'a', 'A':
			return ActLeft
		case 'd', 'D':
			return ActRight
		case 'w', 'W':
			return ActFire
		case ' ':
			return ActStart
		case 'p', 'P':
			return ActPause
		case 'q', 'Q':
			return ActQuit
		case 'y', 'Y':
			return ActConfirm
		case 'n', 'N':
			return ActDeny
		}
	}
	return ActNone
}
