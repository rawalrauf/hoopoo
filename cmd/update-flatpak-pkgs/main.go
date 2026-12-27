// hoopoo:summary=Update Flatpak packages.

package cmd_update_flatpak_pkgs

import (
	"fmt"
	"os"
	"os/exec"

	"hoopoo/pkg/flatpak"
)

func Run(argv []string) {
	// Check if any flatpak apps are installed
	if !flatpak.HasInstalledApps() {
		return // silently exit if no flatpaks
	}

	fmt.Println("\033[32m\nUpdate Flatpak packages\033[0m")

	cmd := exec.Command("flatpak", "update", "-y", "--noninteractive")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error updating flatpak packages: %v\n", err)
		os.Exit(1)
	}
}
