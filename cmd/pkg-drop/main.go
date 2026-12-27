// hoopoo:summary=Remove all the named packages from the system if they're installed (otherwise ignore).
// hoopoo:args=<packages...>
// hoopoo:requires-sudo=true

package cmd_pkg_drop

import (
	"os"
	"os/exec"
)

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		os.Exit(0)
	}

	var installed []string

	for _, pkg := range argv {
		cmd := exec.Command("pacman", "-Q", pkg)
		cmd.Stdout = nil
		cmd.Stderr = nil
		if err := cmd.Run(); err == nil {
			installed = append(installed, pkg)
		}
	}

	if len(installed) == 0 {
		os.Exit(0)
	}

	args := append([]string{"-Rns", "--noconfirm"}, installed...)
	removeCmd := exec.Command("sudo", append([]string{"pacman"}, args...)...)
	removeCmd.Stdout = os.Stdout
	removeCmd.Stderr = os.Stderr
	removeCmd.Stdin = os.Stdin
	removeCmd.Run()
}
