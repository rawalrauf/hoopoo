// hoopoo:summary=Install Arch packages if they are missing
// hoopoo:args=<packages...>
// hoopoo:examples=hoopoo pkg add jq ripgrep
// hoopoo:requires-sudo=true

package cmd_pkg_add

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

	args := append([]string{"pacman", "-S", "--noconfirm", "--needed"}, packages...)
	installCmd := exec.Command("sudo", args...)
	installCmd.Stdout = os.Stdout
	installCmd.Stderr = os.Stderr
	installCmd.Stdin = os.Stdin
	if err := installCmd.Run(); err != nil {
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
