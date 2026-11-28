// Command keyprobe is a diagnostic tool: it enables the enhanced keyboard
// reporting modes the game can use and prints the raw bytes the terminal sends
// for each key press, auto-repeat and release. Press q to quit.
package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

func main() {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		fmt.Fprintln(os.Stderr, "keyprobe: stdin is not a terminal")
		os.Exit(1)
	}
	old, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Fprintln(os.Stderr, "keyprobe:", err)
		os.Exit(1)
	}
	// win32-input-mode, kitty keyboard protocol (flags 1|2|8) and a kitty query.
	fmt.Print("\x1b[?9001h\x1b[>11u\x1b[?u")
	defer func() {
		fmt.Print("\x1b[<u\x1b[?9001l")
		term.Restore(fd, old)
		fmt.Println()
	}()

	fmt.Print("keyprobe: press keys (hold the Left arrow for a second, release it, press 'a'). q quits.\r\n")
	start := time.Now()
	buf := make([]byte, 256)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			return
		}
		fmt.Printf("%6dms  %s\r\n", time.Since(start).Milliseconds(), show(buf[:n]))
		if n == 1 && (buf[0] == 'q' || buf[0] == 3) {
			return
		}
	}
}

func show(b []byte) string {
	var sb strings.Builder
	for _, c := range b {
		switch {
		case c == 0x1b:
			sb.WriteString("ESC")
		case c >= 0x20 && c < 0x7f:
			sb.WriteByte(c)
		default:
			fmt.Fprintf(&sb, "\\x%02x", c)
		}
	}
	return sb.String()
}
