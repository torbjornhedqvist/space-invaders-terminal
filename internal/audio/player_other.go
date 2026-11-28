//go:build !unix

package audio

import "os/exec"

func setProcAttr(*exec.Cmd) {}
