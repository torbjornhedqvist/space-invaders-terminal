package audio

import "sync"

// MaxVoices bounds simultaneous one-shot voices.
const MaxVoices = 16

// headroom scales the mix so several effects together do not clip.
const headroom = 0.8

type voice struct {
	buf   []int16
	pos   int
	group string
	loop  bool
	name  string
}

// Mixer mixes pre-rendered effects. All methods are safe for concurrent use.
type Mixer struct {
	mu     sync.Mutex
	bufs   map[string][]int16
	effs   map[string]*Effect
	voices []voice
	loops  map[string]*voice
	gain   float64
}

// NewMixer renders every effect once. volume is 0..100.
func NewMixer(volume int) *Mixer {
	m := &Mixer{
		bufs:  map[string][]int16{},
		effs:  Effects(),
		loops: map[string]*voice{},
	}
	for name, e := range m.effs {
		m.bufs[name] = e.Render()
	}
	m.SetVolume(volume)
	return m
}

// SetVolume sets the master volume, clamped to 0..100.
func (m *Mixer) SetVolume(v int) {
	v = min(max(v, 0), 100)
	m.mu.Lock()
	m.gain = float64(v) / 100 * headroom
	m.mu.Unlock()
}

// Trigger starts a one-shot effect. It reports false for an unknown name or a
// looping effect. A new effect replaces a running one of the same group.
func (m *Mixer) Trigger(name string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.effs[name]
	if !ok || e.Loop {
		return false
	}
	if e.Group != "" {
		out := m.voices[:0]
		for _, v := range m.voices {
			if v.group != e.Group {
				out = append(out, v)
			}
		}
		m.voices = out
	}
	if len(m.voices) >= MaxVoices {
		m.voices = m.voices[1:]
	}
	m.voices = append(m.voices, voice{buf: m.bufs[name], group: e.Group, name: name})
	return true
}

// SetLoop switches a looping effect on or off.
func (m *Mixer) SetLoop(name string, on bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.effs[name]
	if !ok || !e.Loop {
		return false
	}
	if !on {
		delete(m.loops, name)
		return true
	}
	if _, running := m.loops[name]; !running {
		m.loops[name] = &voice{buf: m.bufs[name], loop: true, name: name}
	}
	return true
}

// Silence stops every voice and loop.
func (m *Mixer) Silence() {
	m.mu.Lock()
	m.voices = m.voices[:0]
	clear(m.loops)
	m.mu.Unlock()
}

// Active reports whether anything is playing.
func (m *Mixer) Active() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.voices) > 0 || len(m.loops) > 0
}

// Playing reports whether the named effect is currently sounding.
func (m *Mixer) Playing(name string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.loops[name]; ok {
		return true
	}
	for _, v := range m.voices {
		if v.name == name {
			return true
		}
	}
	return false
}

// Render mixes the next len(dst) samples into dst.
func (m *Mixer) Render(dst []int16) {
	m.mu.Lock()
	defer m.mu.Unlock()
	acc := make([]int32, len(dst))
	out := m.voices[:0]
	for _, v := range m.voices {
		n := copyMix(acc, v.buf[v.pos:])
		v.pos += n
		if v.pos < len(v.buf) {
			out = append(out, v)
		}
	}
	m.voices = out
	for _, v := range m.loops {
		off := 0
		for off < len(acc) {
			n := copyMix(acc[off:], v.buf[v.pos:])
			off += n
			v.pos += n
			if v.pos >= len(v.buf) {
				v.pos = 0
			}
		}
	}
	for i, a := range acc {
		x := int32(float64(a) * m.gain)
		if x > 32767 {
			x = 32767
		} else if x < -32768 {
			x = -32768
		}
		dst[i] = int16(x)
	}
}

// copyMix adds src into acc and returns how many samples were added.
func copyMix(acc []int32, src []int16) int {
	n := min(len(acc), len(src))
	for i := 0; i < n; i++ {
		acc[i] += int32(src[i])
	}
	return n
}
