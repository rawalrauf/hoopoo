package cmd_voxtype_install

// hoopoo:summary=Install and configure Voxtype dictation.
// hoopoo:requires-sudo=true

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	// Install packages
	fmt.Println("Installing Voxtype...")
	cmd := exec.Command("hoopoo", "pkg", "add", "wtype", "voxtype")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Failed to install voxtype")
		os.Exit(1)
	}

	// Setup configuration
	homeDir := os.Getenv("HOME")
	voxtypeConfigDir := filepath.Join(homeDir, ".config", "voxtype")
	os.MkdirAll(voxtypeConfigDir, 0755)

	hoopooPath := paths.Hoopoo()
	srcConfig := filepath.Join(hoopooPath, "default", "voxtype", "config.toml")
	dstConfig := filepath.Join(voxtypeConfigDir, "config.toml")
	exec.Command("cp", srcConfig, dstConfig).Run()

	// Download model and setup
	fmt.Println("\nDownloading AI model...")
	cmd = exec.Command("voxtype", "setup", "--download", "--no-post-install")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()

	// Enable GPU if Vulkan available
	cmd = exec.Command("hoopoo", "hw", "vulkan")
	if err := cmd.Run(); err == nil {
		fmt.Println("Enabling GPU acceleration...")
		cmd = exec.Command("sudo", "voxtype", "setup", "gpu", "--enable")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintln(os.Stderr, "Warning: Failed to enable GPU acceleration")
		}
	}

	// Setup systemd service
	fmt.Println("Setting up systemd service...")
	cmd = exec.Command("voxtype", "setup", "systemd")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()

	// Restart waybar to show dictation status
	exec.Command("hoopoo", "restart", "waybar").Run()

	// Notify user
	cmd = exec.Command("hoopoo", "notification", "send",
		"-g", "",
		"Voxtype Dictation Ready",
		"Use (Super + Alt + D) keybind to dictate.",
		"--timeout=10000")
	cmd.Run()
}
