package app

import (
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/audio"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
)

// Sounder plays sound effects. *audio.Engine implements it.
type Sounder interface {
	Alive() bool
	Trigger(name string)
	SetUFO(on bool)
	Silence()
}

// effectFor maps a game event to an effect name.
func effectFor(e game.Event) (string, bool) {
	switch e.Kind {
	case game.EvPlayerShot:
		return audio.Shot, true
	case game.EvInvaderKilled:
		return audio.InvaderKilled, true
	case game.EvPlayerHit:
		return audio.PlayerKilled, true
	case game.EvUFOKilled:
		return audio.UFOHit, true
	case game.EvExtraLife:
		return audio.ExtraLife, true
	case game.EvFleetStep:
		return audio.MarchNote(e.N), true
	}
	return "", false
}

// soundOn reports whether real sound is working.
func (a *App) soundOn() bool { return a.snd != nil && a.snd.Alive() }

// notify turns events into sound, or into the terminal bell when no sound
// engine is available (never both).
func (a *App) notify(evs []game.Event) {
	if !a.soundOn() {
		a.bell.Handle(evs)
		return
	}
	for _, e := range evs {
		if name, ok := effectFor(e); ok {
			a.snd.Trigger(name)
		}
	}
}

// syncSound silences everything unless the game is actually running, and keeps
// the mystery ship's warble in step with the game state.
func (a *App) syncSound() {
	if !a.soundOn() {
		return
	}
	if a.mode == ModeGameOver && a.fits {
		a.snd.SetUFO(false) // let the final explosion ring out
		return
	}
	if a.mode != ModePlaying || !a.fits {
		a.snd.Silence()
		return
	}
	a.snd.SetUFO(a.state.UFO.State == game.UFOFlying)
}

// soundStatus is the line shown on the title screen.
func (a *App) soundStatus() string {
	switch {
	case a.soundOn():
		return "sound on"
	case a.cfg.Mute:
		return "sound off (--mute)"
	case a.cfg.SoundHint != "":
		return a.cfg.SoundHint
	}
	return "sound off"
}
