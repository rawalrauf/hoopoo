package cmd_update_orphan_pkgs

// hoopoo:summary=Remove orphaned system packages after updates.
// hoopoo:requires-sudo=true

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"hoopoo/pkg/flatpak"
)

func Run(argv []string) {
	// Remove pacman orphans (includes AUR packages)
	removePacmanOrphans()

	// Remove flatpak orphans (unused runtimes/extensions)
	removeFlatpakOrphans()
}

func removePacmanOrphans() {
	// Find orphaned packages
	cmd := exec.Command("pacman", "-Qtdq")
	output, err := cmd.Output()
	if err != nil {
		return // no orphans found
	}

	orphans := strings.Fields(string(output))
	if len(orphans) == 0 {
		return
	}

	fmt.Println("\033[32m\nRemove orphan system packages\033[0m")

	// Remove each orphan (some might fail, continue anyway)
	for _, pkg := range orphans {
		cmd := exec.Command("sudo", "pacman", "-Rs", "--noconfirm", pkg)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Run() // ignore errors, some packages might be in use
	}

	fmt.Println()
}

func removeFlatpakOrphans() {
	// Only run if flatpaks are installed
	if !flatpak.HasInstalledApps() {
		return
	}

	// Remove unused flatpak runtimes/extensions
	cmd := exec.Command("flatpak", "uninstall", "--unused", "-y", "--noninteractive")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run() // ignore errors, non-critical
}
