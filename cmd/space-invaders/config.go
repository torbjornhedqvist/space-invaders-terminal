package main

import (
	"fmt"
	"io"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/config"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
)

// loadTuning reads the speed configuration (the default file when path is
// empty) and shows its warnings. It must run before the terminal is switched
// to the game screen, because the game screen would hide the warnings.
// interactive says whether stdin is a terminal a person can answer on.
// An error is returned only for a file that was asked for with --config and
// does not exist.
func loadTuning(path string, stdin io.Reader, stderr io.Writer, interactive bool) (game.Tuning, error) {
	res, err := config.Load(path)
	if err != nil {
		return res.Tuning, err
	}
	showWarnings(stderr, stdin, res.Warnings, interactive)
	return res.Tuning, nil
}

// showWarnings prints the warnings and, when a person is there to read them,
// waits for Enter. Without warnings it prints and reads nothing.
func showWarnings(w io.Writer, r io.Reader, warnings []config.Warning, interactive bool) {
	if len(warnings) == 0 {
		return
	}
	for _, x := range warnings {
		fmt.Fprintf(w, "space-invaders: warning: %s\n", x)
	}
	if !interactive {
		return
	}
	fmt.Fprint(w, "Rejected settings use their original values. Press Enter to start... ")
	readLine(r)
	fmt.Fprintln(w)
}

// readLine reads up to and including the next newline, one byte at a time so
// that nothing typed ahead is consumed. End of input also ends the wait.
func readLine(r io.Reader) {
	buf := make([]byte, 1)
	for {
		n, err := r.Read(buf)
		if n == 1 && buf[0] == '\n' || err != nil {
			return
		}
	}
}
