package audio

import (
	"errors"
	"fmt"
	"io"
	"os/exec"
	"time"
)

// Timing constants shared by the player and the engine.
const (
	startupProbe  = 150 * time.Millisecond // how long a new player must stay alive
	shutdownGrace = 200 * time.Millisecond // wait after closing stdin before killing
	latencyMsec   = 30                     // requested player-side buffer
)

// ErrNoPlayer is returned when no usable audio player is found.
var ErrNoPlayer = errors.New("no audio player available (install pulseaudio-utils)")

// candidate is an audio player that accepts raw PCM on standard input.
type candidate struct {
	cmd  string
	args []string
}

// candidates are tried in order. All take 22 050 Hz signed 16-bit mono.
var candidates = []candidate{
	{"pacat", []string{"--playback", "--raw", "--format=s16le", "--rate=22050", "--channels=1",
		fmt.Sprintf("--latency-msec=%d", latencyMsec), "--client-name=space-invaders", "--stream-name=effects"}},
	{"paplay", []string{"--raw", "--format=s16le", "--rate=22050", "--channels=1",
		fmt.Sprintf("--latency-msec=%d", latencyMsec), "--client-name=space-invaders"}},
	{"aplay", []string{"-q", "-t", "raw", "-f", "S16_LE", "-r", "22050", "-c", "1", "-B", "60000"}},
}

// Player is a running audio player process fed through its standard input.
type Player struct {
	Name  string
	stdin io.WriteCloser
	cmd   *exec.Cmd
	done  chan struct{}
}

// StartPlayer launches the first candidate that is installed and stays alive
// for a short probe period. It returns ErrNoPlayer if none works.
func StartPlayer() (*Player, error) {
	for _, c := range candidates {
		path, err := exec.LookPath(c.cmd)
		if err != nil {
			continue
		}
		if p, err := launch(path, c.cmd, c.args); err == nil {
			return p, nil
		}
	}
	return nil, ErrNoPlayer
}

func launch(path, name string, args []string) (*Player, error) {
	cmd := exec.Command(path, args...)
	setProcAttr(cmd)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	// stdout and stderr stay nil: they go to /dev/null, never to the terminal.
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &Player{Name: name, stdin: in, cmd: cmd, done: make(chan struct{})}
	go func() {
		_ = cmd.Wait()
		close(p.done)
	}()
	select {
	case <-p.done:
		return nil, fmt.Errorf("%s exited at start-up", name)
	case <-time.After(startupProbe):
	}
	return p, nil
}

// Write implements io.Writer by sending PCM to the player.
func (p *Player) Write(b []byte) (int, error) { return p.stdin.Write(b) }

// Exited is closed when the player process has ended.
func (p *Player) Exited() <-chan struct{} { return p.done }

// Close stops the player: it closes stdin so the player drains and exits, and
// kills it if it does not do so within a short grace period.
func (p *Player) Close() error {
	_ = p.stdin.Close()
	select {
	case <-p.done:
	case <-time.After(shutdownGrace):
		_ = p.cmd.Process.Kill()
		<-p.done
	}
	return nil
}
