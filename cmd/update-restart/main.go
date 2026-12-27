// hoopoo:summary=Prompt for required reboot or service restarts after updates.

package cmd_update_restart

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	fmt.Println()

	// Check for kernel update
	if isKernelUpdated() {
		if confirmReboot("Linux kernel has been updated. Reboot?") {
			return
		}
	}

	// Check for reboot-required flag
	rebootFlagPath := filepath.Join(paths.State(), "reboot-required")
	if _, err := os.Stat(rebootFlagPath); err == nil {
		if confirmReboot("Updates require reboot. Ready?") {
			return
		}
	}

	// Check if niri binary was deleted (updated)
	if isNiriUpdated() {
		if confirmReboot("Niri has been updated. Reboot?") {
			return
		}
	}

	// Check for service restart flags
	restartServices()
}

func isKernelUpdated() bool {
	// Get running kernel version
	cmd := exec.Command("uname", "-r")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	runningKernel := strings.TrimSpace(string(output))

	// Check all installed kernels
	kernelPaths, err := filepath.Glob("/usr/lib/modules/*/vmlinuz")
	if err != nil {
		return false
	}

	for _, kernelPath := range kernelPaths {
		// Check if this kernel is owned by pacman
		cmd := exec.Command("pacman", "-Qo", kernelPath)
		cmd.Stdout = nil
		cmd.Stderr = nil
		if cmd.Run() != nil {
			continue // not owned by pacman, skip
		}

		// Extract kernel version from path
		installedKernel := filepath.Base(filepath.Dir(kernelPath))

		// If running kernel matches an installed kernel, no update
		if installedKernel == runningKernel {
			return false
		}
	}

	// Running kernel not found in installed kernels = updated
	return true
}

func isNiriUpdated() bool {
	// Get niri PID
	cmd := exec.Command("pgrep", "-x", "niri")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	pid := strings.TrimSpace(string(output))
	if pid == "" {
		return false
	}

	// Read the exe symlink
	exePath := fmt.Sprintf("/proc/%s/exe", pid)
	target, err := os.Readlink(exePath)
	if err != nil {
		return false
	}

	// Check if the binary was deleted (contains "(deleted)")
	return strings.Contains(target, "(deleted)")
}

func confirmReboot(message string) bool {
	cmd := exec.Command("gum", "confirm", message)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if cmd.Run() == nil {
		// User confirmed, reboot
		exec.Command("hoopoo", "system", "reboot").Run()
		return true
	}
	return false
}

func restartServices() {
	stateDir := paths.State()
	pattern := filepath.Join(stateDir, "restart-*-required")

	matches, err := filepath.Glob(pattern)
	if err != nil {
		return
	}

	for _, filePath := range matches {
		filename := filepath.Base(filePath)

		// Extract service name from "restart-SERVICE-required"
		service := strings.TrimPrefix(filename, "restart-")
		service = strings.TrimSuffix(service, "-required")

		fmt.Printf("Restarting %s\n", service)

		// Clear the flag
		exec.Command("hoopoo", "state", "clear", filename).Run()

		// Restart the service
		exec.Command("hoopoo", "restart", service).Run()
	}
}
