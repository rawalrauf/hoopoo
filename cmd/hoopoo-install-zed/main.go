package main

// hoopoo:summary=Install Zed Editor and configure it with the current Hoopoo theme.

import (
	"fmt"
	"os"
	"os/exec"
)

func gumConfirm(message string) bool {
	cmd := exec.Command("gum", "confirm", message)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run() == nil
}

func main() {
	// Confirm installation
	if !gumConfirm("Install Zed Editor?") {
		os.Exit(0)
	}

	fmt.Println("Installing Zed Editor...")
	
	// Install zed and zedtheme packages
	cmd := exec.Command("hoopoo", "pkg", "add", "zed", "zedtheme")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error installing packages: %v\n", err)
		os.Exit(1)
	}

	// Apply Hoopoo theme to Zed via zedtheme
	fmt.Println("\nConfiguring Zed theme...")
	cmd = exec.Command("zedtheme", "setup")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Theme setup failed: %v\n", err)
	}

	// Launch Zed
	fmt.Println("\nLaunching Zed...")
	cmd = exec.Command("setsid", "gtk-launch", "dev.zed.Zed")
	cmd.Start()
}
