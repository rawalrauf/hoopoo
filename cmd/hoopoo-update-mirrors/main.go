package main

// hoopoo:summary=Update pacman mirror list with fastest mirrors.
// hoopoo:requires-sudo=true

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	fmt.Println("Selecting fastest mirrors...")

	cmd := exec.Command(
		"sudo", "reflector",
		"--age", "24",
		"--protocol", "https",
		"--sort", "score",
		"--latest", "10",
		"--save", "/etc/pacman.d/mirrorlist",
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to update mirrors: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✓ Mirror list updated")
	fmt.Println("Syncing package databases...")

	syncCmd := exec.Command("sudo", "pacman", "-Sy")
	syncCmd.Stdout = os.Stdout
	syncCmd.Stderr = os.Stderr

	if err := syncCmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to sync databases: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✓ Databases synced")
}
