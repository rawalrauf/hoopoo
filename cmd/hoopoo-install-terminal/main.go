package main

// hoopoo:summary=Install one of the approved terminals and set it as the default for Hoopoo (Super + Return etc).
// hoopoo:args=<alacritty|foot|ghostty|kitty>
// hoopoo:requires-sudo=true

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"hoopoo/pkg/system/paths"
	"hoopoo/pkg/terminal"
)

func gumConfirm(message string) bool {
	cmd := exec.Command("gum", "confirm", message)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run() == nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo install terminal <alacritty|foot|ghostty|kitty>")
		os.Exit(1)
	}

	terminalName := os.Args[1]

	// Validate terminal name
	terminalInfo, ok := terminal.SupportedTerminals[terminalName]
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown terminal: %s\n", terminalName)
		os.Exit(1)
	}

	// Confirm installation
	if !gumConfirm(fmt.Sprintf("Install %s?", terminalInfo.Name)) {
		os.Exit(0)
	}

	fmt.Printf("Installing %s...\n", terminalInfo.Name)

	// Install package
	cmd := exec.Command("hoopoo", "pkg", "add", terminalName)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to install %s\n", terminalName)
		os.Exit(1)
	}

	homeDir := os.Getenv("HOME")
	hoopooPath := paths.Hoopoo()
	appsDir := filepath.Join(homeDir, ".local", "share", "applications")

	// Copy custom desktop entries with X-TerminalArg* keys
	if terminalName == "alacritty" {
		os.MkdirAll(appsDir, 0755)
		srcDesktop := filepath.Join(hoopooPath, "applications", terminalInfo.DesktopID)
		dstDesktop := filepath.Join(appsDir, terminalInfo.DesktopID)
		exec.Command("cp", srcDesktop, dstDesktop).Run()
	} else if terminalName == "foot" {
		os.MkdirAll(appsDir, 0755)
		srcDesktop := filepath.Join(hoopooPath, "default", "foot", terminalInfo.DesktopID)
		dstDesktop := filepath.Join(appsDir, terminalInfo.DesktopID)
		exec.Command("cp", srcDesktop, dstDesktop).Run()
	}

	// Copy default config for optional terminals when missing
	terminalConfigDir := filepath.Join(homeDir, ".config", terminalName)
	if _, err := os.Stat(terminalConfigDir); os.IsNotExist(err) {
		srcConfig := filepath.Join(hoopooPath, "config", terminalName)
		if _, err := os.Stat(srcConfig); err == nil {
			cmd := exec.Command("cp", "-Rpf", srcConfig, filepath.Join(homeDir, ".config/"))
			cmd.Run()
		}
	}

	// Set as default terminal
	if err := terminal.SetDefault(terminalName); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to set default terminal: %v\n", err)
	}
}
