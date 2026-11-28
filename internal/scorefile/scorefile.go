// Package scorefile persists the high score in the user's data directory.
package scorefile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// MaxScore bounds accepted values so a corrupt file cannot produce nonsense.
const MaxScore = 99999999

// DefaultPath returns $XDG_DATA_HOME/space-invaders/highscore, falling back to
// ~/.local/share. It returns "" if no home directory can be determined.
func DefaultPath() string {
	if d := os.Getenv("XDG_DATA_HOME"); d != "" && filepath.IsAbs(d) {
		return filepath.Join(d, "space-invaders", "highscore")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".local", "share", "space-invaders", "highscore")
}

// Load reads the high score. A missing, unreadable or corrupt file yields 0.
func Load(path string) int {
	if path == "" {
		return 0
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || n < 0 || n > MaxScore {
		return 0
	}
	return n
}

// Save writes the high score atomically (temp file and rename) with mode 0600
// in a directory created with mode 0700.
func Save(path string, score int) error {
	if path == "" {
		return errors.New("scorefile: no path")
	}
	if score < 0 || score > MaxScore {
		return fmt.Errorf("scorefile: score %d out of range", score)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".highscore-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name) // no-op after a successful rename
	if _, err := fmt.Fprintln(tmp, score); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
