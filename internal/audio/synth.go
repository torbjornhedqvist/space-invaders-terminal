// Package audio synthesises arcade-style sound effects and streams them to an
// external audio player. It imitates the original effects; it contains no
// recordings.
package audio

import (
	"math"
	"time"
)

// Output format: signed 16-bit little-endian, mono.
const SampleRate = 22050

// Wave is a waveform.
type Wave int

// Waveforms.
const (
	Square   Wave = iota // pulse with 50 % duty unless Duty is set
	Triangle             // triangle wave
	Noise                // pseudo-random noise held for 1/F samples
)

// Vibrato modulates a layer's frequency sinusoidally.
type Vibrato struct {
	Rate  float64 // Hz
	Depth float64 // peak deviation in Hz
}

// Layer is one voice of an effect.
type Layer struct {
	Wave    Wave
	Duty    float64       // pulse width for Square, 0 means 0.5
	F0, F1  float64       // start and end frequency in Hz (linear sweep); for Noise, the rate at which the noise value changes
	Start   time.Duration // offset inside the effect
	Dur     time.Duration
	Attack  time.Duration
	Decay   float64 // amplitude falls as exp(-Decay * t/Dur); 0 means constant
	Tremolo *Vibrato
	Vibrato *Vibrato
	Gain    float64 // 0..1
}

// Effect is a named sound made of layers. Looping effects are rendered as
// one seamless cycle.
type Effect struct {
	Name   string
	Layers []Layer
	Loop   bool
	Group  string // effects of one group replace each other when triggered
}

// lfsr is a 16-bit linear feedback shift register used as deterministic noise.
type lfsr uint16

func (l *lfsr) next() float64 {
	x := uint16(*l)
	bit := (x ^ x>>2 ^ x>>3 ^ x>>5) & 1
	x = x>>1 | bit<<15
	*l = lfsr(x)
	if x&1 == 1 {
		return 1
	}
	return -1
}

// samples returns the number of samples for a duration.
func samples(d time.Duration) int {
	return int(math.Round(d.Seconds() * SampleRate))
}

// renderLayer adds layer l into acc (float mix buffer), starting at its offset.
// It returns the total number of carrier cycles rendered, which is an integer
// for a seamless loop.
func renderLayer(acc []float64, l Layer) (cycles float64) {
	start := samples(l.Start)
	n := samples(l.Dur)
	if n <= 0 {
		return 0
	}
	duty := l.Duty
	if duty <= 0 || duty >= 1 {
		duty = 0.5
	}
	noise := lfsr(0xACE1)
	held := noise.next()
	var phase, hold float64
	attack := samples(l.Attack)
	for i := 0; i < n && start+i < len(acc); i++ {
		t := float64(i) / SampleRate
		frac := float64(i) / float64(n)
		f := l.F0 + (l.F1-l.F0)*frac
		if l.Vibrato != nil {
			f += l.Vibrato.Depth * math.Sin(2*math.Pi*l.Vibrato.Rate*t)
		}
		var v float64
		switch l.Wave {
		case Square:
			if phase < duty {
				v = 1
			} else {
				v = -1
			}
		case Triangle:
			v = 4*math.Abs(phase-0.5) - 1
		case Noise:
			hold += f / SampleRate
			for hold >= 1 {
				hold--
				held = noise.next()
			}
			v = held
		}
		if l.Wave != Noise {
			phase += f / SampleRate
			cycles += f / SampleRate
			phase -= math.Floor(phase)
		}
		amp := l.Gain
		if l.Decay > 0 {
			amp *= math.Exp(-l.Decay * frac)
		}
		if attack > 0 && i < attack {
			amp *= float64(i) / float64(attack)
		}
		if l.Tremolo != nil {
			amp *= 1 - l.Tremolo.Depth*(0.5+0.5*math.Sin(2*math.Pi*l.Tremolo.Rate*t))
		}
		acc[start+i] += v * amp
	}
	return cycles
}

// Render synthesises the effect. The result is identical on every call.
func (e *Effect) Render() []int16 {
	total := 0
	for _, l := range e.Layers {
		total = max(total, samples(l.Start)+samples(l.Dur))
	}
	acc := make([]float64, total)
	for _, l := range e.Layers {
		renderLayer(acc, l)
	}
	out := make([]int16, total)
	for i, v := range acc {
		out[i] = int16(math.Max(-1, math.Min(1, v)) * 32767)
	}
	return out
}
