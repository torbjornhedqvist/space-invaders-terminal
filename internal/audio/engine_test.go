package audio

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeSink records written PCM and timestamps.
type fakeSink struct {
	mu     sync.Mutex
	data   []byte
	first  time.Time
	writes int
	closed bool
	fail   error
	block  chan struct{} // if set, Write blocks until closed
}

func (f *fakeSink) Write(p []byte) (int, error) {
	if f.block != nil {
		<-f.block
		return 0, errors.New("closed while blocked")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return 0, f.fail
	}
	if f.writes == 0 {
		f.first = time.Now()
	}
	f.writes++
	f.data = append(f.data, p...)
	return len(p), nil
}

func (f *fakeSink) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.closed {
		f.closed = true
		if f.block != nil {
			close(f.block)
		}
	}
	return nil
}

func (f *fakeSink) isClosed() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.closed
}

func (f *fakeSink) snapshot() (int, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.data), f.writes
}

func (f *fakeSink) nonSilent() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return bytes.IndexFunc(f.data, func(r rune) bool { return r != 0 }) >= 0
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func TestEngineWritesSoundWithinLeadAndStaysIdle(t *testing.T) {
	sink := &fakeSink{}
	e := NewEngine(Options{Volume: 100, Sink: sink})
	defer e.Close()

	time.Sleep(60 * time.Millisecond)
	if n, _ := sink.snapshot(); n != 0 {
		t.Fatalf("idle engine wrote %d bytes", n)
	}
	t0 := time.Now()
	e.Trigger(Shot)
	waitFor(t, "first write", func() bool { _, w := sink.snapshot(); return w > 0 })
	if d := sink.first.Sub(t0); d > 40*time.Millisecond {
		t.Fatalf("first audio %v after the trigger", d)
	}
	waitFor(t, "audible data", sink.nonSilent)
	// Once the effect has finished the engine goes idle again.
	waitFor(t, "idle", func() bool { return !e.mix.Active() })
	n1, _ := sink.snapshot()
	time.Sleep(60 * time.Millisecond)
	if n2, _ := sink.snapshot(); n2 != n1 {
		t.Fatal("engine kept writing while idle")
	}
}

func TestEnginePacesAgainstWallClock(t *testing.T) {
	sink := &fakeSink{}
	e := NewEngine(Options{Volume: 50, Sink: sink})
	defer e.Close()
	e.SetUFO(true)
	time.Sleep(400 * time.Millisecond)
	e.SetUFO(false)
	n, _ := sink.snapshot()
	secs := float64(n) / 2 / SampleRate
	// 0.4 s elapsed plus the 20 ms lead, give or take scheduling.
	if secs < 0.38 || secs > 0.50 {
		t.Fatalf("wrote %.3f s of audio in 0.4 s", secs)
	}
}

func TestEngineFailsOnWriteErrorAndStops(t *testing.T) {
	sink := &fakeSink{fail: errors.New("broken pipe")}
	e := NewEngine(Options{Volume: 100, Sink: sink})
	defer e.Close()
	if !e.Alive() {
		t.Fatal("should start alive")
	}
	e.Trigger(Shot)
	waitFor(t, "failure", func() bool { return !e.Alive() })
	e.Trigger(PlayerKilled) // must be harmless now
	e.SetUFO(true)
	if e.mix.Active() {
		t.Fatal("a dead engine must not accept sounds")
	}
	if !sink.isClosed() {
		t.Fatal("sink should be closed on failure")
	}
}

func TestEngineDetectsStalledPlayer(t *testing.T) {
	sink := &fakeSink{block: make(chan struct{})}
	e := NewEngine(Options{Volume: 100, Sink: sink})
	e.Trigger(Shot)
	start := time.Now()
	waitFor(t, "stall detection", func() bool { return !e.Alive() })
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("stall detected after %v", d)
	}
	done := make(chan struct{})
	go func() { e.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Close hung on a stalled sink")
	}
}

func TestEngineCloseIsIdempotentAndStopsGoroutines(t *testing.T) {
	sink := &fakeSink{}
	e := NewEngine(Options{Volume: 100, Sink: sink})
	e.SetUFO(true)
	time.Sleep(30 * time.Millisecond)
	e.Close()
	e.Close()
	if !sink.isClosed() || e.Alive() {
		t.Fatal("Close should close the sink and mark the engine dead")
	}
	n1, _ := sink.snapshot()
	time.Sleep(40 * time.Millisecond)
	if n2, _ := sink.snapshot(); n2 != n1 {
		t.Fatal("writes continued after Close")
	}
}

func TestEngineSilenceAndPlaying(t *testing.T) {
	sink := &fakeSink{}
	e := NewEngine(Options{Volume: 100, Sink: sink})
	defer e.Close()
	e.SetUFO(true)
	if !e.Playing(UFO) {
		t.Fatal("ufo should be playing")
	}
	e.Silence()
	if e.Playing(UFO) || e.mix.Active() {
		t.Fatal("silence failed")
	}
	e.SetUFO(false) // no-op when already off
}

func TestEnginePlayEveryEffect(t *testing.T) {
	sink := &fakeSink{}
	e := NewEngine(Options{Volume: 100, Sink: sink})
	defer e.Close()
	if err := e.Play("nope"); err != ErrUnknownEffect {
		t.Fatalf("err = %v", err)
	}
	for _, name := range []string{Shot, UFOHit, UFO} {
		if err := e.Play(name); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if !sink.nonSilent() {
		t.Fatal("nothing audible was written")
	}
}

func TestStartUsesStubPlayerAndRestartsItAfterItDies(t *testing.T) {
	dir := t.TempDir()
	stub(t, dir, "pacat", "sleep 0.4")
	onlyPath(t, dir)
	var failures []string
	var mu sync.Mutex
	e, p, err := Start(100, func(s string) { mu.Lock(); failures = append(failures, s); mu.Unlock() })
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if p.Name != "pacat" || !e.Alive() {
		t.Fatal("engine should start on the stub")
	}
	select {
	case <-p.Exited():
	case <-time.After(3 * time.Second):
		t.Fatal("stub never exited")
	}
	// The engine notices the dead player on its next write and restarts it.
	e.Trigger(PlayerKilled)
	waitFor(t, "restart", func() bool { return e.Restarts() == 1 })
	if !e.Alive() {
		t.Fatal("a single player failure must not end sound")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(failures) == 0 || e.Reason() == "" {
		t.Fatal("failure was not reported")
	}
}

func TestStartWithoutPlayer(t *testing.T) {
	onlyPath(t, t.TempDir())
	if _, _, err := Start(50, nil); err != ErrNoPlayer {
		t.Fatalf("err = %v", err)
	}
}

func TestEngineRestartsAfterWriteErrorThenContinues(t *testing.T) {
	bad := &fakeSink{fail: errors.New("broken pipe")}
	good := &fakeSink{}
	restarts := 0
	e := NewEngine(Options{Volume: 100, Sink: bad, Restart: func() (Sink, error) { restarts++; return good, nil }})
	defer e.Close()
	e.Trigger(Shot)
	waitFor(t, "sound on the new sink", good.nonSilent)
	if !e.Alive() || restarts != 1 || !bad.isClosed() {
		t.Fatalf("alive=%v restarts=%d oldClosed=%v", e.Alive(), restarts, bad.isClosed())
	}
}

func TestEngineGivesUpAfterRepeatedFailures(t *testing.T) {
	var sinks []*fakeSink
	mk := func() *fakeSink { s := &fakeSink{fail: errors.New("broken pipe")}; sinks = append(sinks, s); return s }
	e := NewEngine(Options{Volume: 100, Sink: mk(), Restart: func() (Sink, error) { return mk(), nil }})
	defer e.Close()
	for i := 0; i < 20 && e.Alive(); i++ {
		e.Trigger(Shot)
		time.Sleep(30 * time.Millisecond)
	}
	waitFor(t, "giving up", func() bool { return !e.Alive() })
	if r := e.Reason(); !strings.Contains(r, "giving up") {
		t.Fatalf("reason %q", r)
	}
	if e.Restarts() != maxRestarts {
		t.Fatalf("restarts = %d, want %d", e.Restarts(), maxRestarts)
	}
}

func TestEngineEndsWhenRestartFails(t *testing.T) {
	bad := &fakeSink{fail: errors.New("broken pipe")}
	e := NewEngine(Options{Volume: 100, Sink: bad, Restart: func() (Sink, error) { return nil, ErrNoPlayer }})
	defer e.Close()
	e.Trigger(Shot)
	waitFor(t, "death", func() bool { return !e.Alive() })
	if !strings.Contains(e.Reason(), "restart failed") {
		t.Fatalf("reason %q", e.Reason())
	}
}

func TestStalledPlayerIsRestarted(t *testing.T) {
	stuck := &fakeSink{block: make(chan struct{})}
	good := &fakeSink{}
	e := NewEngine(Options{Volume: 100, Sink: stuck, Restart: func() (Sink, error) { return good, nil }})
	defer e.Close()
	e.Trigger(Shot)
	waitFor(t, "recovery", good.nonSilent)
	if !e.Alive() || !strings.Contains(e.Reason(), "write stalled") {
		t.Fatalf("alive=%v reason=%q", e.Alive(), e.Reason())
	}
}

type panicSink struct{ fakeSink }

func (p *panicSink) Write([]byte) (int, error) { panic("sink exploded") }

// A panic on the writer goroutine must not crash the program: sound fails
// and the game falls back to the bell.
func TestEngineRecoversFromPanic(t *testing.T) {
	e := NewEngine(Options{Volume: 100, Sink: &panicSink{}})
	defer e.Close()
	e.Trigger(Shot)
	waitFor(t, "failure after panic", func() bool { return !e.Alive() })
	if !strings.Contains(e.Reason(), "internal error: sink exploded") {
		t.Fatalf("reason %q", e.Reason())
	}
}
