package config

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
)

const examplePath = "../../config.example.yaml"

func TestExampleFileLoadsWithoutWarningsAndEqualsDefaults(t *testing.T) {
	// Act
	res, err := Load(examplePath)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings: %v", res.Warnings)
	}
	if res.Tuning != game.DefaultTuning() {
		t.Errorf("tuning = %+v, want the defaults %+v", res.Tuning, game.DefaultTuning())
	}
}

// TestExampleFileDocumentsEveryKey checks that each key of the table is in the
// file, set to its default, with a comment directly above it that states the
// default and the allowed range.
func TestExampleFileDocumentsEveryKey(t *testing.T) {
	// Arrange
	raw, err := os.ReadFile(examplePath)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(raw), "\n")
	groupRe := regexp.MustCompile(`^([a-z_]+):\s*$`)
	keyRe := regexp.MustCompile(`^  ([a-z_]+): (\d+)\s*$`)

	// Act: index "group.key" -> (value, comment block above)
	type entry struct {
		value   string
		comment string
	}
	found := map[string]entry{}
	group := ""
	for i, l := range lines {
		if m := groupRe.FindStringSubmatch(l); m != nil {
			group = m[1]
			continue
		}
		m := keyRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		var block []string
		for j := i - 1; j >= 0 && strings.HasPrefix(strings.TrimSpace(lines[j]), "#"); j-- {
			block = append(block, strings.TrimSpace(lines[j]))
		}
		found[group+"."+m[1]] = entry{value: m[2], comment: strings.Join(block, " ")}
	}

	// Assert
	if len(found) != len(params) {
		t.Errorf("file has %d keys, table has %d", len(found), len(params))
	}
	for _, p := range params {
		e, ok := found[p.Name()]
		if !ok {
			t.Errorf("%s is missing from the example file", p.Name())
			continue
		}
		if e.value != fmt.Sprint(p.Def) {
			t.Errorf("%s: file says %s, default is %d", p.Name(), e.value, p.Def)
		}
		if !regexp.MustCompile(fmt.Sprintf(`Default %d[ ,]`, p.Def)).MatchString(e.comment) {
			t.Errorf("%s: comment does not state \"Default %d\"", p.Name(), p.Def)
		}
		if !strings.Contains(e.comment, fmt.Sprintf("allowed %d-%d.", p.Min, p.Max)) {
			t.Errorf("%s: comment does not state \"allowed %d-%d.\"", p.Name(), p.Min, p.Max)
		}
		if !strings.Contains(e.comment, "Higher") {
			t.Errorf("%s: comment does not say what a higher value does", p.Name())
		}
	}
}

// TestExampleFileHasNoPersonalData keeps this public file free of names,
// hosts and home-directory paths.
func TestExampleFileHasNoPersonalData(t *testing.T) {
	raw, err := os.ReadFile(examplePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"/home/", "/Users/", "@", "token", "password"} {
		if strings.Contains(strings.ToLower(string(raw)), strings.ToLower(bad)) {
			t.Errorf("example file contains %q", bad)
		}
	}
}
