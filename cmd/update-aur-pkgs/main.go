// hoopoo:summary=Update AUR packages if any are installed.

package cmd_update_aur_pkgs

import (
	"fmt"
	"os"
	"os/exec"
)

func Run(argv []string) {
	// Check if any AUR packages are installed (foreign packages)
	if !hasAURPackages() {
		return // silently exit if no AUR packages
	}

	// Check if AUR is accessible
	if !isAURAccessible() {
		fmt.Println("\033[31m\nAUR is unavailable (so skipping updates)\033[0m")
		fmt.Println()
		return
	}

	fmt.Println("\033[32m\nUpdate AUR packages\033[0m")

	cmd := exec.Command("yay", "-Sua", "--noconfirm", "--cleanafter", "--ignore", "gcc14,gcc14-libs")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error updating AUR packages: %v\n", err)
		os.Exit(1)
	}

	fmt.Println()
}

// hasAURPackages checks if any foreign (AUR) packages are installed
func hasAURPackages() bool {
	cmd := exec.Command("pacman", "-Qem")
	return cmd.Run() == nil
}

// isAURAccessible checks if AUR is accessible via hoopoo-pkg-aur-accessible
func isAURAccessible() bool {
	cmd := exec.Command("hoopoo", "pkg", "aur", "accessible")
	return cmd.Run() == nil
}
