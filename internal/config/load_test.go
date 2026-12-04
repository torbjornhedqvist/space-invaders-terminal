package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
)

func write(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// listing returns the names, sizes and modes of the entries of dir.
func listing(t *testing.T, dir string) []string {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range ents {
		fi, err := e.Info()
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, e.Name()+" "+fi.Mode().String()+" "+fi.ModTime().String())
	}
	return out
}

func TestLoadExplicitFile(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	p := write(t, dir, "c.yaml", "bombs:\n  speed: 2\n")

	// Act
	res, err := Load(p)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := game.DefaultTuning()
	want.BombSpeed = 2
	if res.Tuning != want || !res.Found || res.Path != p || len(res.Warnings) != 0 {
		t.Errorf("result = %+v", res)
	}
}

func TestLoadWarningNamesTheFile(t *testing.T) {
	// Arrange
	p := write(t, t.TempDir(), "c.yaml", "bombs:\n  spead: 2\n")

	// Act
	res, err := Load(p)

	// Assert
	if err != nil || len(res.Warnings) != 1 {
		t.Fatalf("err=%v warnings=%v", err, res.Warnings)
	}
	if got := res.Warnings[0].String(); got != p+`:2: unknown key "bombs.spead" (ignored)` {
		t.Errorf("warning = %q", got)
	}
}

func TestLoadMissingExplicitFileIsAnError(t *testing.T) {
	// Arrange
	p := filepath.Join(t.TempDir(), "nope.yaml")

	// Act
	res, err := Load(p)

	// Assert
	if !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), p) {
		t.Errorf("err = %v, want not-exist naming %s", err, p)
	}
	if res.Tuning != game.DefaultTuning() {
		t.Error("tuning must still be the defaults")
	}
}

func TestLoadMissingDefaultFileIsSilent(t *testing.T) {
	// Arrange
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	// Act
	res, err := Load("")

	// Assert
	if err != nil || res.Found || len(res.Warnings) != 0 || res.Tuning != game.DefaultTuning() {
		t.Errorf("res=%+v err=%v, want silent defaults", res, err)
	}
	if !strings.HasSuffix(res.Path, filepath.Join("space-invaders", "config.yaml")) {
		t.Errorf("path = %q", res.Path)
	}
}

func TestLoadReadsDefaultFile(t *testing.T) {
	// Arrange
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	if err := os.MkdirAll(filepath.Join(xdg, "space-invaders"), 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(xdg, "space-invaders"), "config.yaml", "saucer:\n  speed: 4\n")

	// Act
	res, err := Load("")

	// Assert
	if err != nil || !res.Found || res.Tuning.SaucerSpeed != 4 {
		t.Errorf("res=%+v err=%v", res, err)
	}
}

func TestLoadWithoutHomeUsesDefaults(t *testing.T) {
	// Arrange: no XDG directory and no home directory
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")

	// Act
	res, err := Load("")

	// Assert
	if err != nil || res.Found || res.Path != "" || res.Tuning != game.DefaultTuning() {
		t.Errorf("res=%+v err=%v", res, err)
	}
}

func TestDefaultPath(t *testing.T) {
	tests := []struct {
		name, xdg, home, want string
	}{
		{"xdg set", "/x/cfg", "/h", "/x/cfg/space-invaders/config.yaml"},
		{"xdg relative is ignored", "rel/cfg", "/h", "/h/.config/space-invaders/config.yaml"},
		{"xdg unset", "", "/h", "/h/.config/space-invaders/config.yaml"},
		{"no home", "", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			t.Setenv("XDG_CONFIG_HOME", tc.xdg)
			t.Setenv("HOME", tc.home)

			// Act / Assert
			if got := DefaultPath(); got != tc.want {
				t.Errorf("DefaultPath() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLoadWholeFileProblems(t *testing.T) {
	dir := t.TempDir()
	big := write(t, dir, "big.yaml", "bombs:\n  speed: 2\n"+strings.Repeat("#", MaxFileSize))
	sub := filepath.Join(dir, "sub.yaml")
	if err := os.Mkdir(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	bad := write(t, dir, "bad.yaml", "bombs: [1\n")
	tests := []struct{ name, path, contains string }{
		{"oversized", big, "larger than 64 KiB, file ignored, using the default speeds"},
		{"directory", sub, "not a regular file, file ignored, using the default speeds"},
		{"bad syntax", bad, "not valid YAML"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Act
			res, err := Load(tc.path)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if res.Tuning != game.DefaultTuning() {
				t.Errorf("tuning = %+v, want defaults", res.Tuning)
			}
			if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0].String(), tc.contains) ||
				!strings.HasPrefix(res.Warnings[0].String(), tc.path) {
				t.Errorf("warnings = %v, want one with %q", res.Warnings, tc.contains)
			}
		})
	}
}

func TestLoadFileOfExactlyMaxSizeIsRead(t *testing.T) {
	// Arrange
	head := "bombs:\n  speed: 2\n"
	p := write(t, t.TempDir(), "c.yaml", head+strings.Repeat("#", MaxFileSize-len(head)))

	// Act
	res, err := Load(p)

	// Assert
	if err != nil || len(res.Warnings) != 0 || res.Tuning.BombSpeed != 2 {
		t.Errorf("res=%+v err=%v", res, err)
	}
}

func TestLoadUnreadableFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read every file")
	}
	// Arrange
	p := write(t, t.TempDir(), "c.yaml", "bombs:\n  speed: 2\n")
	if err := os.Chmod(p, 0); err != nil {
		t.Fatal(err)
	}

	// Act
	res, err := Load(p)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if res.Tuning != game.DefaultTuning() || len(res.Warnings) != 1 ||
		!strings.Contains(res.Warnings[0].String(), "cannot read it (permission denied)") {
		t.Errorf("res=%+v", res)
	}
}

func TestLoadNeverModifiesTheDirectory(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	p := write(t, dir, "c.yaml", "bombs:\n  speed: 2\n  spead: 1\n")
	before := listing(t, dir)

	// Act
	for _, path := range []string{p, filepath.Join(dir, "missing.yaml"), dir} {
		_, _ = Load(path)
	}

	// Assert
	if after := listing(t, dir); strings.Join(after, "|") != strings.Join(before, "|") {
		t.Errorf("directory changed:\n before %v\n after  %v", before, after)
	}
}
