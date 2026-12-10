package main

// hoopoo:summary=Install VS Code and configure Hoopoo defaults for secrets, updates, and theme.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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
	if !gumConfirm("Install VSCode?") {
		os.Exit(0)
	}

	fmt.Println("Installing VSCode...")

	// Install VSCode package
	cmd := exec.Command("hoopoo", "pkg", "add", "visual-studio-code-bin")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error installing VSCode: %v\n", err)
		os.Exit(1)
	}

	homeDir := os.Getenv("HOME")

	// Create directories
	vscodeDir := filepath.Join(homeDir, ".vscode")
	codeUserDir := filepath.Join(homeDir, ".config", "Code", "User")
	os.MkdirAll(vscodeDir, 0755)
	os.MkdirAll(codeUserDir, 0755)

	// Create argv.json for password-store configuration
	argvJSON := `// This configuration file allows you to pass permanent command line arguments to VS Code.
// Only a subset of arguments is currently supported to reduce the likelihood of breaking
// the installation.
//
// PLEASE DO NOT CHANGE WITHOUT UNDERSTANDING THE IMPACT
//
// NOTE: Changing this file requires a restart of VS Code.
{
  "password-store":"gnome-libsecret"
}
`
	argvPath := filepath.Join(vscodeDir, "argv.json")
	if err := os.WriteFile(argvPath, []byte(argvJSON), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to write argv.json: %v\n", err)
	}

	// Create settings.json to disable auto-update
	settingsJSON := `{
  "update.mode": "none"
}
`
	settingsPath := filepath.Join(codeUserDir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(settingsJSON), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to write settings.json: %v\n", err)
	}

	// Apply Hoopoo theme to VSCode
	fmt.Println("\nApplying Hoopoo theme...")
	cmd = exec.Command("hoopoo", "theme", "set", "vscode")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Theme setup failed: %v\n", err)
	}

	// Launch VSCode
	fmt.Println("\nLaunching VSCode...")
	cmd = exec.Command("setsid", "gtk-launch", "code")
	cmd.Start()
}
