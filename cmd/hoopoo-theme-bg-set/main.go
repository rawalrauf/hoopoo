// hoopoo:summary=Set the current background image.
// hoopoo:args=<path-to-image>
// hoopoo:examples=hoopoo theme bg set ~/Pictures/wallpaper.png

package cmd_theme_bg_set

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"hoopoo/pkg/system/paths"
	"hoopoo/pkg/system/process"
)

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo theme bg set <path-to-image>")
		os.Exit(1)
	}

	backgroundPath, err := filepath.Abs(argv[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error resolving path: %v\n", err)
		os.Exit(1)
	}

	if _, err := os.Stat(backgroundPath); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "File does not exist: %s\n", backgroundPath)
		os.Exit(1)
	}

	currentBackgroundLink := filepath.Join(paths.UserConfig(), "hoopoo/current/background")

	os.Remove(currentBackgroundLink)
	if err := os.Symlink(backgroundPath, currentBackgroundLink); err != nil {
		fmt.Fprintf(os.Stderr, "error creating symlink: %v\n", err)
		os.Exit(1)
	}

	process.KillForce("swaybg")

	cmd := exec.Command("swaybg", "-i", currentBackgroundLink, "-m", "fill")
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to start swaybg: %v\n", err)
	}
}
