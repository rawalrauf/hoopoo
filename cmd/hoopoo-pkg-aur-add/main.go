// hoopoo:summary=Add the named packages to the system from the AUR if they're missing. Returns false if it couldn't be done.
// hoopoo:args=<packages...>

package cmd_pkg_aur_add

import (
	"fmt"
	"os"
	"os/exec"
)

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		os.Exit(1)
	}

	packages := argv

	missingCmd := exec.Command("hoopoo", append([]string{"pkg", "missing"}, packages...)...)
	if err := missingCmd.Run(); err != nil {
		os.Exit(0)
	}

	yayCmd := exec.Command("yay", append([]string{"-S", "--noconfirm", "--needed"}, packages...)...)
	yayCmd.Stdout = os.Stdout
	yayCmd.Stderr = os.Stderr
	yayCmd.Stdin = os.Stdin
	if err := yayCmd.Run(); err != nil {
		os.Exit(1)
	}

	for _, pkg := range packages {
		cmd := exec.Command("pacman", "-Q", pkg)
		cmd.Stdout = nil
		cmd.Stderr = nil
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "\033[31mError: Package '%s' did not install\033[0m\n", pkg)
			os.Exit(1)
		}
	}

	os.Exit(0)
}
