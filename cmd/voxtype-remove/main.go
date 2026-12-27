// hoopoo:summary=Remove Voxtype dictation and its configuration.
// hoopoo:requires-sudo=true

package cmd_voxtype_remove

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"hoopoo/pkg/system/paths"
	"hoopoo/pkg/system/systemd"
)

func Run(argv []string) {
	// Check if voxtype is installed
	if _, err := exec.LookPath("voxtype"); err != nil {
		fmt.Println("Voxtype is not installed.")
		os.Exit(0)
	}

	fmt.Println("Removing Voxtype dictation...")

	// Stop voxtype service
	systemd.Stop("voxtype.service")

	// Remove systemd service files
	configDir := paths.UserConfig()
	servicePattern := filepath.Join(configDir, "systemd", "user", "voxtype*")
	if matches, err := filepath.Glob(servicePattern); err == nil {
		for _, file := range matches {
			os.Remove(file)
		}
	}

	// Reload systemd daemon
	exec.Command("systemctl", "--user", "daemon-reload").Run()

	// Remove packages (wtype and voxtype)
	fmt.Println("Removing packages: wtype, voxtype")
	cmd := exec.Command("hoopoo", "pkg", "drop", "wtype", "voxtype")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error removing packages: %v\n", err)
		os.Exit(1)
	}

	// Remove config directory
	voxConfigDir := filepath.Join(configDir, "voxtype")
	if err := os.RemoveAll(voxConfigDir); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to remove config: %v\n", err)
	}

	// Remove data directory
	homeDir, _ := os.UserHomeDir()
	voxDataDir := filepath.Join(homeDir, ".local", "share", "voxtype")
	if err := os.RemoveAll(voxDataDir); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to remove data: %v\n", err)
	}

	fmt.Println("Voxtype dictation removed successfully.")
}
