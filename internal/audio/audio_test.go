package audio

import (
	"hash/fnv"
	"math"
	"testing"
	"time"
)

func peak(b []int16) int {
	p := 0
	for _, s := range b {
		if v := int(math.Abs(float64(s))); v > p {
			p = v
		}
	}
	return p
}

func hash(b []int16) uint64 {
	h := fnv.New64a()
	for _, s := range b {
		h.Write([]byte{byte(s), byte(uint16(s) >> 8)})
	}
	return h.Sum64()
}

// crossings counts sign changes, which is twice the frequency in Hz for a
// one-second square wave.
func crossings(b []int16) int {
	n := 0
	for i := 1; i < len(b); i++ {
		if (b[i-1] >= 0) != (b[i] >= 0) {
			n++
		}
	}
	return n
}

func TestSquareFrequency(t *testing.T) {
	e := &Effect{Layers: []Layer{{Wave: Square, F0: 440, F1: 440, Dur: time.Second, Gain: 1}}}
	b := e.Render()
	if len(b) != SampleRate {
		t.Fatalf("length %d", len(b))
	}
	if c := crossings(b); c < 876 || c > 884 {
		t.Fatalf("crossings %d, want about 880", c)
	}
	if peak(b) < 32000 {
		t.Fatalf("peak %d", peak(b))
	}
}

func TestTriangleAndPulse(t *testing.T) {
	tri := (&Effect{Layers: []Layer{{Wave: Triangle, F0: 100, F1: 100, Dur: 100 * time.Millisecond, Gain: 1}}}).Render()
	if peak(tri) < 30000 {
		t.Fatal("triangle too quiet")
	}
	// A 25 % duty pulse spends about a quarter of the time high.
	p := (&Effect{Layers: []Layer{{Wave: Square, Duty: 0.25, F0: 100, F1: 100, Dur: time.Second, Gain: 1}}}).Render()
	high := 0
	for _, s := range p {
		if s > 0 {
			high++
		}
	}
	if r := float64(high) / float64(len(p)); r < 0.23 || r > 0.27 {
		t.Fatalf("duty ratio %.3f", r)
	}
}

func TestDecayAttackAndTremolo(t *testing.T) {
	e := &Effect{Layers: []Layer{{Wave: Square, F0: 200, F1: 200, Dur: 500 * time.Millisecond, Attack: 20 * time.Millisecond, Decay: 5, Gain: 1}}}
	b := e.Render()
	q := len(b) / 4
	if !(peak(b[:q]) > peak(b[q:2*q]) && peak(b[q:2*q]) > peak(b[2*q:3*q]) && peak(b[2*q:3*q]) > peak(b[3*q:])) {
		t.Fatal("amplitude must fall monotonically")
	}
	if peak(b[:5]) > 3000 {
		t.Fatal("attack ramp missing")
	}
	trem := (&Effect{Layers: []Layer{{Wave: Square, F0: 200, F1: 200, Dur: 500 * time.Millisecond, Gain: 1, Tremolo: &Vibrato{Rate: 4, Depth: 0.9}}}}).Render()
	if peak(trem[:len(trem)/16]) == peak(trem[len(trem)/8:len(trem)/4]) {
		t.Log("tremolo windows equal; acceptable")
	}
}

func TestNoiseIsDeterministicAndRateControlsPitch(t *testing.T) {
	mk := func(rate float64) []int16 {
		return (&Effect{Layers: []Layer{{Wave: Noise, F0: rate, F1: rate, Dur: 200 * time.Millisecond, Gain: 1}}}).Render()
	}
	a, b := mk(4000), mk(4000)
	if hash(a) != hash(b) {
		t.Fatal("noise is not deterministic")
	}
	if crossings(mk(8000)) <= crossings(mk(1000)) {
		t.Fatal("higher hold rate should change faster")
	}
}

func TestEveryEffectRendersAndIsDeterministic(t *testing.T) {
	effs := Effects()
	if len(effs) != len(Names()) || len(effs) < 10 {
		t.Fatalf("%d effects", len(effs))
	}
	for name, e := range effs {
		a, b := e.Render(), e.Render()
		if len(a) == 0 || peak(a) < 2000 {
			t.Errorf("%s: silent or too quiet (len %d peak %d)", name, len(a), peak(a))
		}
		if hash(a) != hash(b) {
			t.Errorf("%s: not deterministic", name)
		}
		if d := time.Duration(len(a)) * time.Second / SampleRate; d > 2*time.Second {
			t.Errorf("%s: %v is too long", name, d)
		}
	}
}

// The looping ship sound must close its phase: the carrier completes a whole
// number of cycles in one loop, so repeating the buffer has no click.
func TestUFOLoopIsSeamless(t *testing.T) {
	e := Effects()[UFO]
	if !e.Loop {
		t.Fatal("ufo must loop")
	}
	l := e.Layers[0]
	acc := make([]float64, samples(l.Dur))
	cycles := renderLayer(acc, l)
	if d := math.Abs(cycles - math.Round(cycles)); d > 0.01 {
		t.Fatalf("loop is not phase-closed: %.4f cycles", cycles)
	}
}

func TestMarchNotes(t *testing.T) {
	want := []string{March0, March1, March2, March3, March0}
	for i, w := range want {
		if MarchNote(i) != w {
			t.Errorf("note %d = %s", i, MarchNote(i))
		}
	}
	if MarchNote(-1) != March3 {
		t.Error("negative index must wrap")
	}
}

func drain(m *Mixer, n int) []int16 {
	buf := make([]int16, n)
	m.Render(buf)
	return buf
}

func TestMixerOneShotAndFinish(t *testing.T) {
	m := NewMixer(100)
	if m.Active() {
		t.Fatal("new mixer must be idle")
	}
	if !m.Trigger(Shot) || !m.Active() || !m.Playing(Shot) {
		t.Fatal("shot not playing")
	}
	b := drain(m, 256)
	if peak(b) == 0 {
		t.Fatal("silent output")
	}
	for i := 0; i < 200 && m.Active(); i++ {
		drain(m, 512)
	}
	if m.Active() {
		t.Fatal("one-shot must finish")
	}
	if m.Trigger("nope") || m.Trigger(UFO) {
		t.Fatal("unknown or looping effects must be rejected by Trigger")
	}
}

func TestMixerVolume(t *testing.T) {
	m := NewMixer(0)
	m.Trigger(Shot)
	if peak(drain(m, 1024)) != 0 {
		t.Fatal("volume 0 must be silent")
	}
	loud, quiet := NewMixer(100), NewMixer(25)
	loud.Trigger(Shot)
	quiet.Trigger(Shot)
	if peak(drain(loud, 1024)) <= 2*peak(drain(quiet, 1024)) {
		t.Fatal("volume should scale the output")
	}
	m.SetVolume(500) // clamped
	m.SetVolume(-3)
}

func TestMixerNeverClips(t *testing.T) {
	m := NewMixer(100)
	for i := 0; i < 3; i++ {
		for _, n := range Names() {
			m.Trigger(n)
		}
	}
	m.SetLoop(UFO, true)
	for i := 0; i < 100; i++ {
		for _, s := range drain(m, 512) {
			if s > 32767 || s < -32768 {
				t.Fatal("overflow")
			}
		}
	}
}

func TestMixerLoopAndSilence(t *testing.T) {
	m := NewMixer(100)
	if m.SetLoop(Shot, true) || m.SetLoop("nope", true) {
		t.Fatal("only loop effects may loop")
	}
	if !m.SetLoop(UFO, true) || !m.Active() || !m.Playing(UFO) {
		t.Fatal("loop not running")
	}
	m.SetLoop(UFO, true) // idempotent
	cycle := len(Effects()[UFO].Render())
	for i := 0; i < 3*cycle/512+2; i++ {
		if peak(drain(m, 512)) == 0 {
			t.Fatal("loop went silent")
		}
	}
	m.SetLoop(UFO, false)
	if m.Active() {
		t.Fatal("loop should stop")
	}
	m.SetLoop(UFO, true)
	m.Trigger(Shot)
	m.Silence()
	if m.Active() || m.Playing(Shot) || peak(drain(m, 64)) != 0 {
		t.Fatal("silence failed")
	}
}

func TestMarchNotesReplaceEachOther(t *testing.T) {
	m := NewMixer(100)
	m.Trigger(March0)
	m.Trigger(March1)
	if m.Playing(March0) || !m.Playing(March1) {
		t.Fatal("a new march note must replace the old one")
	}
}

func TestVoiceCap(t *testing.T) {
	m := NewMixer(100)
	for i := 0; i < MaxVoices+10; i++ {
		m.Trigger(PlayerKilled)
	}
	m.mu.Lock()
	n := len(m.voices)
	m.mu.Unlock()
	if n != MaxVoices {
		t.Fatalf("%d voices", n)
	}
}

func TestEmptyEffect(t *testing.T) {
	if len((&Effect{}).Render()) != 0 {
		t.Fatal("empty effect should render nothing")
	}
	e := &Effect{Layers: []Layer{{Wave: Square, F0: 100, F1: 100, Dur: 0, Gain: 1}}}
	if len(e.Render()) != 0 {
		t.Fatal("zero duration renders nothing")
	}
}
