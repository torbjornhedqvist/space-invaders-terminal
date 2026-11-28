//go:build unix

package audio

import (
	"os/exec"
	"syscall"
)

// setProcAttr puts the player in its own process group so terminal signals
// aimed at the game do not reach it; it ends when its stdin closes.
func setProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}
