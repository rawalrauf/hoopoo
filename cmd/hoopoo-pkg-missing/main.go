// hoopoo:summary=Returns true if any of the named packages are missing from the system (or false if they're all there).
// hoopoo:args=<packages...>

package cmd_pkg_missing

import (
	"os"
	"os/exec"
)

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		os.Exit(1)
	}

	for _, pkg := range argv {
		cmd := exec.Command("pacman", "-Q", pkg)
		cmd.Stdout = nil
		cmd.Stderr = nil
		if err := cmd.Run(); err != nil {
			os.Exit(0)
		}
	}

	os.Exit(1)
}
