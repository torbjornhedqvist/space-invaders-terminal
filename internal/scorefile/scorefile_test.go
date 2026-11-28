package scorefile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRoundTripAndPermissions(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "sub", "highscore")
	if err := Save(p, 4210); err != nil {
		t.Fatal(err)
	}
	if got := Load(p); got != 4210 {
		t.Fatalf("Load=%d", got)
	}
	fi, _ := os.Stat(p)
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("file mode %v", fi.Mode().Perm())
	}
	di, _ := os.Stat(filepath.Dir(p))
	if di.Mode().Perm() != 0o700 {
		t.Errorf("dir mode %v", di.Mode().Perm())
	}
	entries, _ := os.ReadDir(filepath.Dir(p))
	if len(entries) != 1 {
		t.Errorf("temp files left behind: %d entries", len(entries))
	}
}

func TestLoadToleratesBadFiles(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{"empty": "", "text": "hello", "neg": "-5", "huge": "99999999999", "ok": " 77\n"}
	want := map[string]int{"empty": 0, "text": 0, "neg": 0, "huge": 0, "ok": 77}
	for name, content := range cases {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := Load(p); got != want[name] {
			t.Errorf("%s: %d want %d", name, got, want[name])
		}
	}
	if Load(filepath.Join(dir, "missing")) != 0 || Load("") != 0 {
		t.Error("missing file or empty path must give 0")
	}
}

func TestSaveErrors(t *testing.T) {
	if Save("", 1) == nil {
		t.Error("empty path must fail")
	}
	if Save(filepath.Join(t.TempDir(), "x"), -1) == nil || Save(filepath.Join(t.TempDir(), "x"), MaxScore+1) == nil {
		t.Error("out of range must fail")
	}
	dir := t.TempDir()
	blocker := filepath.Join(dir, "file")
	_ = os.WriteFile(blocker, nil, 0o600)
	if Save(filepath.Join(blocker, "sub", "hs"), 1) == nil {
		t.Error("unwritable location must fail")
	}
}

func TestDefaultPath(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "/data")
	if got := DefaultPath(); got != "/data/space-invaders/highscore" {
		t.Errorf("xdg: %q", got)
	}
	t.Setenv("XDG_DATA_HOME", "relative")
	t.Setenv("HOME", "/home/u")
	if got := DefaultPath(); got != "/home/u/.local/share/space-invaders/highscore" {
		t.Errorf("home: %q", got)
	}
}
