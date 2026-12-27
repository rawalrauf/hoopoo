// hoopoo:summary=Ensure the Hoopoo and Arch keyring packages are installed and populated.
// hoopoo:requires-sudo=true

package cmd_update_keyring

import (
	"fmt"
	"os"
	"os/exec"
)

const hoopooKeyID = "D3931CBE26A484582489EEB7394AFBE6E502DB8F"

func Run(argv []string) {
	// Check if hoopoo-keyring needs setup
	if needsHoopooKeyring() {
		setupHoopooKeyring()
	}

	// Always update archlinux-keyring (can change without version bump)
	updateArchKeyring()
}

func needsHoopooKeyring() bool {
	// Check if hoopoo-keyring package is missing
	if exec.Command("hoopoo", "pkg", "missing", "hoopoo-keyring").Run() == nil {
		return true
	}

	// Check if the key is in pacman-key
	cmd := exec.Command("sudo", "pacman-key", "--list-keys", hoopooKeyID)
	cmd.Stdout = nil
	cmd.Stderr = nil
	return cmd.Run() != nil
}

func setupHoopooKeyring() {
	// Receive the Hoopoo key
	fmt.Println("Setting up Hoopoo keyring...")
	cmd := exec.Command("sudo", "pacman-key", "--recv-keys", hoopooKeyID, "--keyserver", "keyserver.ubuntu.com")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error receiving key: %v\n", err)
		os.Exit(1)
	}

	// Locally sign the key
	cmd = exec.Command("sudo", "pacman-key", "--lsign-key", hoopooKeyID)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error signing key: %v\n", err)
		os.Exit(1)
	}

	// Sync package databases (needed before installing hoopoo-keyring)
	cmd = exec.Command("sudo", "pacman", "-Sy")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error syncing databases: %v\n", err)
		os.Exit(1)
	}

	// Install hoopoo-keyring package
	cmd = exec.Command("hoopoo", "pkg", "add", "hoopoo-keyring")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error installing hoopoo-keyring: %v\n", err)
		os.Exit(1)
	}

	// Verify the key is now in the keyring
	cmd = exec.Command("sudo", "pacman-key", "--list-keys", hoopooKeyID)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()
}

func updateArchKeyring() {
	fmt.Println("\033[32m\nUpdate Arch signing keys\033[0m")

	// Always reinstall archlinux-keyring (can be updated without version bump)
	cmd := exec.Command("sudo", "pacman", "-Sy", "--noconfirm", "archlinux-keyring")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error updating archlinux-keyring: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Keys are correct")
}
