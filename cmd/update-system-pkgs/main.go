// hoopoo:summary=Update system packages with pacman.
// hoopoo:requires-sudo=true

package cmd_update_system_pkgs

import (
	"fmt"
	"os"
	"os/exec"
)

func Run(argv []string) {
	// Update pacman packages
	fmt.Println("\033[32m\nUpdate system packages\033[0m")

	cmd := exec.Command("sudo", "pacman", "-Syyu", "--noconfirm")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error updating system packages: %v\n", err)
		os.Exit(1)
	}
}
