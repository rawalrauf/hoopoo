package main

// hoopoo:summary=Install a package with confirmation prompt.
// hoopoo:args=<package-name> [launch-command]
// hoopoo:examples=hoopoo pkg install with confirm lmstudio-bin | hoopoo pkg install with confirm cursor-bin cursor
// hoopoo:group=pkg
// hoopoo:name=install with confirm
// hoopoo:hidden=true

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo pkg install with confirm <package-name> [launch-command]")
		os.Exit(1)
	}

	packageName := os.Args[1]
	
	// Derive display name from package name (remove -bin suffix, capitalize)
	displayName := strings.TrimSuffix(packageName, "-bin")
	displayName = strings.Title(displayName)
	
	// Ask for confirmation
	confirmCmd := exec.Command("gum", "confirm", fmt.Sprintf("Install %s?", displayName))
	confirmCmd.Stdin = os.Stdin
	confirmCmd.Stdout = os.Stdout
	confirmCmd.Stderr = os.Stderr
	if confirmCmd.Run() != nil {
		os.Exit(0) // User cancelled
	}

	// Install package
	fmt.Printf("Installing %s...\n", displayName)
	installCmd := exec.Command("hoopoo", "pkg", "add", packageName)
	installCmd.Stdout = os.Stdout
	installCmd.Stderr = os.Stderr
	installCmd.Stdin = os.Stdin
	if err := installCmd.Run(); err != nil {
		os.Exit(1)
	}

	// Launch if launch command provided
	if len(os.Args) > 2 {
		launchCmd := os.Args[2]
		fmt.Printf("\nLaunching %s...\n", displayName)
		cmd := exec.Command("setsid", launchCmd)
		cmd.Start()
	}
}
