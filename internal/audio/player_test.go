package audio

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// stub writes an executable shell script called name into dir.
func stub(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nPATH=/usr/bin:/bin\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func onlyPath(t *testing.T, dir string) {
	t.Helper()
	t.Setenv("PATH", dir)
}

const consume = "cat > /dev/null"

func TestStartPlayerPrefersPacat(t *testing.T) {
	dir := t.TempDir()
	stub(t, dir, "pacat", consume)
	stub(t, dir, "paplay", consume)
	stub(t, dir, "aplay", consume)
	onlyPath(t, dir)
	p, err := StartPlayer()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if p.Name != "pacat" {
		t.Fatalf("picked %s", p.Name)
	}
	if _, err := p.Write(make([]byte, 100)); err != nil {
		t.Fatal(err)
	}
}

func TestStartPlayerFallsThroughBrokenPlayers(t *testing.T) {
	dir := t.TempDir()
	stub(t, dir, "pacat", "exit 1") // fails at once, e.g. server unreachable
	stub(t, dir, "aplay", consume)
	onlyPath(t, dir)
	p, err := StartPlayer()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if p.Name != "aplay" {
		t.Fatalf("picked %s, want aplay after skipping the broken pacat", p.Name)
	}
}

func TestStartPlayerNoneAvailable(t *testing.T) {
	dir := t.TempDir()
	onlyPath(t, dir)
	if _, err := StartPlayer(); err != ErrNoPlayer {
		t.Fatalf("err = %v", err)
	}
	stub(t, dir, "pacat", "exit 3")
	if _, err := StartPlayer(); err != ErrNoPlayer {
		t.Fatalf("all broken: err = %v", err)
	}
}

func TestPlayerCloseKillsStubbornProcess(t *testing.T) {
	dir := t.TempDir()
	stub(t, dir, "pacat", "exec sleep 30") // ignores stdin EOF
	onlyPath(t, dir)
	p, err := StartPlayer()
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	p.Close()
	if time.Since(start) > 2*time.Second {
		t.Fatal("Close took too long")
	}
	select {
	case <-p.Exited():
	default:
		t.Fatal("process still running after Close")
	}
}

func TestPlayerExitedClosesWhenProcessEnds(t *testing.T) {
	dir := t.TempDir()
	stub(t, dir, "pacat", "sleep 0.4")
	onlyPath(t, dir)
	p, err := StartPlayer()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	select {
	case <-p.Exited():
	case <-time.After(3 * time.Second):
		t.Fatal("Exited never closed")
	}
}

func TestPlayerOutputNeverReachesTerminal(t *testing.T) {
	dir := t.TempDir()
	stub(t, dir, "pacat", "echo noise; echo more-noise >&2; cat > /dev/null")
	onlyPath(t, dir)
	p, err := StartPlayer()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if p.cmd.Stdout != nil || p.cmd.Stderr != nil {
		t.Fatal("stdout/stderr must be discarded (nil -> /dev/null)")
	}
}
