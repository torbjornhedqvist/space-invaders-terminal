package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/config"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
)

// countingReader records how much was read from it.
type countingReader struct {
	r    *strings.Reader
	read int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.read += n
	return n, err
}

var two = []config.Warning{
	{File: "c.yaml", Line: 2, Key: "bombs.speed", Msg: "9 is outside 1-6, using default 4"},
	{File: "c.yaml", Line: 5, Msg: `unknown key "x" (ignored)`},
}

func TestShowWarningsNoneIsSilent(t *testing.T) {
	// Arrange
	var out bytes.Buffer
	in := &countingReader{r: strings.NewReader("\n")}

	// Act
	showWarnings(&out, in, nil, true)

	// Assert
	if out.Len() != 0 || in.read != 0 {
		t.Errorf("output %q, read %d bytes; want neither", out.String(), in.read)
	}
}

func TestShowWarningsInteractiveWaitsForEnter(t *testing.T) {
	// Arrange: text typed ahead after the Enter must not be consumed
	var out bytes.Buffer
	in := &countingReader{r: strings.NewReader("abc\nxyz")}

	// Act
	showWarnings(&out, in, two, true)

	// Assert
	want := "space-invaders: warning: c.yaml:2: bombs.speed: 9 is outside 1-6, using default 4\n" +
		"space-invaders: warning: c.yaml:5: unknown key \"x\" (ignored)\n" +
		"Rejected settings use their original values. Press Enter to start... \n"
	if out.String() != want {
		t.Errorf("output:\n%q\nwant\n%q", out.String(), want)
	}
	if in.read != 4 {
		t.Errorf("read %d bytes, want 4 (up to and including the newline)", in.read)
	}
}

func TestShowWarningsEndOfInputDoesNotHang(t *testing.T) {
	// Arrange
	var out bytes.Buffer

	// Act
	showWarnings(&out, strings.NewReader(""), two, true)

	// Assert
	if !strings.Contains(out.String(), "Press Enter") {
		t.Errorf("output %q", out.String())
	}
}

func TestShowWarningsNonInteractiveDoesNotWait(t *testing.T) {
	// Arrange
	var out bytes.Buffer
	in := &countingReader{r: strings.NewReader("\n")}

	// Act
	showWarnings(&out, in, two, false)

	// Assert
	if in.read != 0 || strings.Contains(out.String(), "Press Enter") {
		t.Errorf("read %d bytes, output %q; want no prompt and no read", in.read, out.String())
	}
	if strings.Count(out.String(), "warning:") != 2 {
		t.Errorf("output %q, want both warnings", out.String())
	}
}

func TestLoadTuning(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.yaml")
	bad := filepath.Join(dir, "bad.yaml")
	for p, s := range map[string]string{good: "bombs:\n  speed: 2\n", bad: "bombs:\n  speed: 99\n"} {
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want := game.DefaultTuning()
	want.BombSpeed = 2

	t.Run("good file, nothing printed", func(t *testing.T) {
		// Arrange
		var out bytes.Buffer

		// Act
		got, err := loadTuning(good, strings.NewReader(""), &out, true)

		// Assert
		if err != nil || got != want || out.Len() != 0 {
			t.Errorf("got %+v err=%v out=%q", got, err, out.String())
		}
	})
	t.Run("bad value, warning shown, original speed", func(t *testing.T) {
		// Arrange
		var out bytes.Buffer

		// Act
		got, err := loadTuning(bad, strings.NewReader("\n"), &out, true)

		// Assert
		if err != nil || got != game.DefaultTuning() || !strings.Contains(out.String(), "99 is outside 1-6") {
			t.Errorf("got %+v err=%v out=%q", got, err, out.String())
		}
	})
	t.Run("missing explicit file is an error", func(t *testing.T) {
		// Act
		_, err := loadTuning(filepath.Join(dir, "nope.yaml"), strings.NewReader(""), &bytes.Buffer{}, true)

		// Assert
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("err = %v, want not-exist", err)
		}
	})
	t.Run("missing default file is silent", func(t *testing.T) {
		// Arrange
		t.Setenv("XDG_CONFIG_HOME", t.TempDir())
		var out bytes.Buffer

		// Act
		got, err := loadTuning("", strings.NewReader(""), &out, true)

		// Assert
		if err != nil || got != game.DefaultTuning() || out.Len() != 0 {
			t.Errorf("got %+v err=%v out=%q", got, err, out.String())
		}
	})
}
