package game

import (
	"os/exec"
	"strings"
	"testing"
)

// TestNoUIDependencies enforces the architecture rule that the game rules do
// not depend on rendering or terminal packages.
func TestNoUIDependencies(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Skipf("go list unavailable: %v", err)
	}
	for _, dep := range strings.Fields(string(out)) {
		for _, banned := range []string{"tcell", "/gfx", "/term", "/app", "golang.org/x/term"} {
			if strings.Contains(dep, banned) {
				t.Errorf("game must not depend on %s", dep)
			}
		}
	}
}
