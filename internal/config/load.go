package config

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
)

// MaxFileSize bounds how much of the file is read, so that a wrong file
// (a log, a disk image) cannot cause a large read.
const MaxFileSize = 64 << 10

// Result is what Load found.
type Result struct {
	Tuning   game.Tuning // the speeds to play with; always valid
	Warnings []Warning   // problems to show the user before the game starts
	Path     string      // the file looked at, "" if there was none to look at
	Found    bool        // the file existed and was read
}

// DefaultPath returns $XDG_CONFIG_HOME/space-invaders/config.yaml, falling
// back to ~/.config/space-invaders/config.yaml. It returns "" if no home
// directory can be determined. A relative XDG_CONFIG_HOME is ignored, as the
// XDG specification requires.
func DefaultPath() string {
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" && filepath.IsAbs(d) {
		return filepath.Join(d, "space-invaders", "config.yaml")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".config", "space-invaders", "config.yaml")
}

// Load reads the configuration. If path is "" the default path is used and a
// missing file is normal (the original speeds are returned, no warning). If
// path is not "" it was asked for explicitly, and a missing file is an error.
// Every other problem becomes a warning and the game starts anyway; the file
// is never written.
func Load(path string) (Result, error) {
	explicit := path != ""
	if !explicit {
		path = DefaultPath()
	}
	res := Result{Tuning: game.DefaultTuning(), Path: path}
	if path == "" {
		return res, nil
	}
	whole := func(format string, args ...any) Result {
		res.Warnings = []Warning{{File: path, Msg: fmt.Sprintf(format, args...) + ", file ignored, using the default speeds"}}
		return res
	}

	fi, err := os.Stat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if explicit {
			return res, fmt.Errorf("configuration file %s: %w", path, fs.ErrNotExist)
		}
		return res, nil
	case err != nil:
		return whole("cannot read it (%v)", unwrap(err)), nil
	case !fi.Mode().IsRegular():
		return whole("not a regular file"), nil
	}

	f, err := os.Open(path)
	if err != nil {
		return whole("cannot read it (%v)", unwrap(err)), nil
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxFileSize+1))
	if err != nil {
		return whole("cannot read it (%v)", unwrap(err)), nil
	}
	if len(data) > MaxFileSize {
		return whole("larger than %d KiB", MaxFileSize>>10), nil
	}

	res.Found = true
	res.Tuning, res.Warnings = parse(data, path)
	return res, nil
}

// unwrap returns the underlying error of a *PathError, whose text then does
// not repeat the path.
func unwrap(err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err
	}
	return err
}
