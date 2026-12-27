// hoopoo:summary=Returns true if all of the named packages are installed on the system (or false if any of them are missing).
// hoopoo:args=<packages...>

package cmd_pkg_present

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
			os.Exit(1)
		}
	}

	os.Exit(0)
}
