package audio

import "time"

func ms(n int) time.Duration { return time.Duration(n) * time.Millisecond }

// Effect names.
const (
	March0        = "march0"
	March1        = "march1"
	March2        = "march2"
	March3        = "march3"
	Shot          = "shot"
	InvaderKilled = "invaderKilled"
	PlayerKilled  = "playerKilled"
	UFO           = "ufo"
	UFOHit        = "ufoHit"
	ExtraLife     = "extraLife"
)

// march returns one of the four descending bass notes of the fleet march.
func march(name string, hz float64) *Effect {
	return &Effect{Name: name, Group: "march", Layers: []Layer{
		{Wave: Square, Duty: 0.25, F0: hz, F1: hz, Dur: ms(90), Attack: ms(2), Decay: 3.5, Gain: 0.9},
		{Wave: Triangle, F0: hz * 2, F1: hz * 2, Dur: ms(70), Decay: 5, Gain: 0.3},
	}}
}

// note is a short square-wave note at a fixed pitch.
func note(start time.Duration, hz float64) Layer {
	return Layer{Wave: Square, Duty: 0.5, F0: hz, F1: hz, Start: start, Dur: ms(70), Attack: ms(2), Decay: 1.5, Gain: 0.5}
}

// All effects, defined as data so they can be tuned by ear (see --sound-test).
// They imitate the arcade's analog effects; they are not recordings.
var effectList = []*Effect{
	march(March0, 110),
	march(March1, 98),
	march(March2, 87),
	march(March3, 82),
	{Name: Shot, Layers: []Layer{
		{Wave: Square, Duty: 0.5, F0: 1400, F1: 300, Dur: ms(130), Attack: ms(1), Decay: 2.5, Gain: 0.6},
	}},
	{Name: InvaderKilled, Layers: []Layer{
		{Wave: Noise, F0: 6000, F1: 1000, Dur: ms(110), Decay: 3, Gain: 0.6},
		{Wave: Square, Duty: 0.5, F0: 200, F1: 80, Dur: ms(110), Decay: 3, Gain: 0.4},
	}},
	{Name: PlayerKilled, Layers: []Layer{
		{Wave: Noise, F0: 4000, F1: 250, Dur: ms(1600), Decay: 2.2, Gain: 0.8,
			Tremolo: &Vibrato{Rate: 12, Depth: 0.5}},
		{Wave: Square, Duty: 0.5, F0: 120, F1: 35, Dur: ms(1600), Decay: 2.2, Gain: 0.3},
	}},
	// One seamless cycle: an integer number of vibrato periods (4 x 125 ms) and
	// an integer number of carrier cycles (700 Hz x 0.5 s), no decay.
	{Name: UFO, Loop: true, Layers: []Layer{
		{Wave: Square, Duty: 0.5, F0: 700, F1: 700, Dur: ms(500), Gain: 0.35,
			Vibrato: &Vibrato{Rate: 8, Depth: 250}},
	}},
	{Name: UFOHit, Layers: []Layer{
		{Wave: Square, Duty: 0.5, F0: 300, F1: 1600, Dur: ms(220), Decay: 1, Gain: 0.5},
		{Wave: Square, Duty: 0.5, F0: 1600, F1: 300, Start: ms(220), Dur: ms(230), Decay: 2.5, Gain: 0.5},
	}},
	{Name: ExtraLife, Layers: []Layer{
		note(0, 523), note(ms(80), 659), note(ms(160), 784), note(ms(240), 1047),
	}},
}

// Effects returns the effect table by name.
func Effects() map[string]*Effect {
	m := make(map[string]*Effect, len(effectList))
	for _, e := range effectList {
		m[e.Name] = e
	}
	return m
}

// Names lists the effect names in a stable order (used by --sound-test).
func Names() []string {
	out := make([]string, len(effectList))
	for i, e := range effectList {
		out[i] = e.Name
	}
	return out
}

// MarchNote returns the effect name for fleet step n.
func MarchNote(n int) string {
	return [...]string{March0, March1, March2, March3}[((n%4)+4)%4]
}
