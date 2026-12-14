// hoopoo:summary=Display a "Done!" or "Failed!" message and wait for user to press any key.
// hoopoo:args=[exit-code]

package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"golang.org/x/term"
)

func main() {
	code := 0
	if len(os.Args) > 1 {
		if c, err := strconv.Atoi(os.Args[1]); err == nil {
			code = c
		}
	}

	// Open /dev/tty - if it fails, no terminal available, exit silently
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		os.Exit(0)
	}
	defer tty.Close()

	// Drain queued tty bytes (gum 2.0 leaves query replies)
	buf := make([]byte, 1)
	for {
		// Try to read with 100ms timeout
		tty.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
		_, err := tty.Read(buf)
		if err != nil {
			// Timeout or error means no more data
			break
		}
		// Got data, keep draining
	}
	// Clear any deadline for the actual wait
	tty.SetReadDeadline(time.Time{})

	// Print message to tty
	if code == 0 {
		fmt.Fprint(tty, "\n\033[32m● \033[0mDone! Press any key to close...")
	} else {
		fmt.Fprintf(tty, "\n\033[31m● \033[0mFailed (exit code %d)! Press any key to close...", code)
	}

	// Set terminal to raw mode (non-canonical, single-key input)
	fd := int(tty.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		// Fallback: if raw mode fails, just wait for Enter
		fmt.Fprintln(tty)
		os.Exit(0)
	}
	defer term.Restore(fd, oldState)

	// Wait for single keypress (any key works in raw mode)
	tty.Read(buf)

	// Restore terminal before printing newline
	term.Restore(fd, oldState)

	// Print newline
	fmt.Fprintln(tty)
}
