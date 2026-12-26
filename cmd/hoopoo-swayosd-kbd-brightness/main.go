// hoopoo:summary=Display keyboard brightness level using SwayOSD on the current monitor.
// hoopoo:args=<0-100>
// hoopoo:examples=hoopoo swayosd kbd brightness 0 | hoopoo swayosd kbd brightness 50 | hoopoo swayosd kbd brightness 100

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		os.Exit(1)
	}

	percent, err := strconv.Atoi(os.Args[1])
	if err != nil || percent < 0 || percent > 100 {
		os.Exit(1)
	}

	progress := float64(percent) / 100.0
	if progress == 0.0 {
		progress = 0.01
	}

	cmd := exec.Command("hoopoo", "swayosd", "client",
		"--custom-icon", "keyboard-brightness-symbolic",
		"--custom-progress", fmt.Sprintf("%.2f", progress),
		"--custom-progress-text", fmt.Sprintf("%d%%", percent),
	)

	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}
