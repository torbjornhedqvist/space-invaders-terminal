package audio

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"
)

// Pacing constants (see design section 7).
const (
	leadMs       = 20                     // audio kept ahead of the wall clock
	pollInterval = 5 * time.Millisecond   // pacing loop period
	chunkSamples = 512                    // largest single write
	stallTimeout = 250 * time.Millisecond // a write this slow means the player is stuck
)

// Sink receives raw PCM. *Player implements it.
type Sink interface {
	io.Writer
	io.Closer
}

// Engine mixes effects and streams them, paced against the wall clock, to a
// sink. It never blocks the caller: all writing happens on its own goroutine.
type Engine struct {
	mix       *Mixer
	now       func() time.Time
	restart   func() (Sink, error)
	onFailure func(string)

	mu       sync.Mutex // guards sink, restarts
	sink     Sink
	restarts []time.Time
	stalled  atomic.Bool

	wake chan struct{}
	quit chan struct{}
	wg   sync.WaitGroup
	once sync.Once

	dead       atomic.Bool
	reason     atomic.Value // string: the most recent failure
	writeStart atomic.Int64 // unix nanoseconds of the write in progress, 0 if none
}

// Options configure NewEngine.
type Options struct {
	Volume int              // 0..100
	Sink   Sink             // required
	Now    func() time.Time // nil for the wall clock
	// Restart starts a fresh sink after the current one failed. nil means a
	// failure is final.
	Restart func() (Sink, error)
	// OnFailure is called with a description of every failure (may be nil).
	OnFailure func(string)
}

// NewEngine starts the writer goroutine on the given sink.
func NewEngine(o Options) *Engine {
	e := &Engine{
		mix:       NewMixer(o.Volume),
		sink:      o.Sink,
		now:       o.Now,
		restart:   o.Restart,
		onFailure: o.OnFailure,
		wake:      make(chan struct{}, 1),
		quit:      make(chan struct{}),
	}
	if e.now == nil {
		e.now = time.Now
	}
	e.wg.Add(2)
	go e.run()
	go e.watchdog()
	return e
}

// Restart limits: a player that keeps failing is given up on.
const (
	maxRestarts   = 5
	restartWindow = time.Minute
)

// Start detects a player and starts an engine on it. If the player later dies
// or stalls it is restarted (a few times) before sound is given up.
// onFailure may be nil.
func Start(volume int, onFailure func(string)) (*Engine, *Player, error) {
	p, err := StartPlayer()
	if err != nil {
		return nil, nil, err
	}
	e := NewEngine(Options{
		Volume:    volume,
		Sink:      p,
		OnFailure: onFailure,
		Restart:   func() (Sink, error) { return StartPlayer() },
	})
	return e, p, nil
}

// Alive reports whether sound is still working.
func (e *Engine) Alive() bool { return !e.dead.Load() }

func (e *Engine) poke() {
	select {
	case e.wake <- struct{}{}:
	default:
	}
}

// Trigger plays a one-shot effect by name. It is a no-op if sound has failed.
func (e *Engine) Trigger(name string) {
	if e.dead.Load() {
		return
	}
	if e.mix.Trigger(name) {
		e.poke()
	}
}

// SetUFO switches the mystery-ship warble on or off.
func (e *Engine) SetUFO(on bool) {
	if e.dead.Load() {
		return
	}
	if e.mix.SetLoop(UFO, on) && on {
		e.poke()
	}
}

// Silence stops everything that is playing.
func (e *Engine) Silence() { e.mix.Silence() }

// Playing reports whether the named effect is sounding.
func (e *Engine) Playing(name string) bool { return e.mix.Playing(name) }

// Wait blocks until nothing is playing or the timeout expires.
func (e *Engine) Wait(timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for e.mix.Active() && e.Alive() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(time.Duration(leadMs+latencyMsec) * time.Millisecond) // let the tail play out
}

// ErrUnknownEffect is returned by Play for an unknown effect name.
var ErrUnknownEffect = errors.New("unknown effect")

// Play triggers an effect (one-shot or loop for half a second) and waits for
// it to finish. It is used by --sound-test.
func (e *Engine) Play(name string) error {
	eff, ok := Effects()[name]
	if !ok {
		return ErrUnknownEffect
	}
	if eff.Loop {
		e.SetUFO(true)
		time.Sleep(1500 * time.Millisecond)
		e.SetUFO(false)
	} else {
		e.Trigger(name)
		e.Wait(3 * time.Second)
	}
	if !e.Alive() {
		return errors.New("audio player stopped")
	}
	return nil
}

// Reason returns the most recent failure, or "" if there has been none. A
// non-empty reason with Alive() true means the player was restarted.
func (e *Engine) Reason() string {
	r, _ := e.reason.Load().(string)
	return r
}

func (e *Engine) currentSink() Sink {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.sink
}

// fail marks sound as dead for good and releases the sink.
func (e *Engine) fail(why string) {
	if e.dead.Swap(true) {
		return
	}
	e.note(why)
	e.mix.Silence()
	_ = e.currentSink().Close()
}

func (e *Engine) note(why string) {
	e.reason.Store(why)
	if e.onFailure != nil {
		e.onFailure(why)
	}
}

// recoverFrom handles a failed write. It restarts the player unless the engine
// is shutting down or has failed too often. It reports whether to carry on.
func (e *Engine) recoverFrom(why string) bool {
	if e.dead.Load() {
		return false
	}
	if e.stalled.Swap(false) {
		why = "write stalled"
	}
	if e.restart == nil {
		e.fail(why)
		return false
	}
	now := time.Now()
	e.mu.Lock()
	recent := e.restarts[:0]
	for _, t := range e.restarts {
		if now.Sub(t) < restartWindow {
			recent = append(recent, t)
		}
	}
	e.restarts = recent
	tooMany := len(e.restarts) >= maxRestarts
	old := e.sink
	e.mu.Unlock()
	if tooMany {
		e.fail("giving up after repeated failures: " + why)
		return false
	}
	e.note(why + " (restarting player)")
	_ = old.Close()
	fresh, err := e.restart()
	if err != nil {
		e.fail("restart failed: " + err.Error())
		return false
	}
	e.mu.Lock()
	e.sink = fresh
	e.restarts = append(e.restarts, now)
	e.mu.Unlock()
	if e.dead.Load() { // closed while we were restarting
		_ = fresh.Close()
		return false
	}
	return true
}

// recoverPanic turns a panic on one of the engine's goroutines into a sound
// failure. An unrecovered panic there would end the program without
// restoring the terminal; this way the game carries on with the bell.
func (e *Engine) recoverPanic() {
	if r := recover(); r != nil {
		e.fail(fmt.Sprintf("internal error: %v", r))
	}
}

// Restarts reports how many times the player has been restarted recently.
func (e *Engine) Restarts() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.restarts)
}

// Close stops the engine and the player. It is safe to call more than once.
func (e *Engine) Close() {
	e.once.Do(func() {
		close(e.quit)
		e.dead.Store(true)
		_ = e.currentSink().Close() // also unblocks a write that is stuck
		e.wg.Wait()
	})
}

// run is the pacing writer. While nothing plays it sleeps; while something
// plays it keeps about leadMs of audio ahead of the wall clock.
func (e *Engine) run() {
	defer e.wg.Done()
	defer e.recoverPanic()
	samples := make([]int16, chunkSamples)
	bytes := make([]byte, 2*chunkSamples)
	lead := SampleRate * leadMs / 1000
	for {
		if !e.mix.Active() {
			select {
			case <-e.wake:
			case <-e.quit:
				return
			}
			continue
		}
		t0 := e.now()
		written := 0
	pace:
		for e.mix.Active() {
			elapsed := e.now().Sub(t0)
			target := int(elapsed.Seconds()*SampleRate) + lead
			for written < target {
				n := min(chunkSamples, target-written)
				e.mix.Render(samples[:n])
				for i, s := range samples[:n] {
					binary.LittleEndian.PutUint16(bytes[2*i:], uint16(s))
				}
				sink := e.currentSink()
				e.writeStart.Store(time.Now().UnixNano())
				_, err := sink.Write(bytes[:2*n])
				e.writeStart.Store(0)
				if err != nil {
					if !e.recoverFrom("write failed: " + err.Error()) {
						return
					}
					break pace // new player: restart the pacing clock
				}
				written += n
			}
			select {
			case <-time.After(pollInterval):
			case <-e.quit:
				return
			}
		}
	}
}

// watchdog declares the player dead if a write hangs, and closes the sink so
// the blocked write returns.
func (e *Engine) watchdog() {
	defer e.wg.Done()
	defer e.recoverPanic()
	t := time.NewTicker(stallTimeout / 5)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			if ws := e.writeStart.Load(); ws != 0 && time.Since(time.Unix(0, ws)) > stallTimeout {
				// Closing the sink makes the blocked write return an error, which
				// the writer then handles (restart or give up).
				e.stalled.Store(true)
				_ = e.currentSink().Close()
				e.writeStart.Store(0)
			}
		case <-e.quit:
			return
		}
	}
}
