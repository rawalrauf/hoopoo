package main

// hoopoo:summary=Install Helix and configure it to use the current Hoopoo theme.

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
	if !gumConfirm("Install Helix?") {
		os.Exit(0)
	}

	fmt.Println("Installing Helix...")

	// Install Helix package
	cmd := exec.Command("hoopoo", "pkg", "add", "helix")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error installing Helix: %v\n", err)
		os.Exit(1)
	}

	homeDir := os.Getenv("HOME")

	// Create Helix themes directory
	helixThemesDir := filepath.Join(homeDir, ".config", "helix", "themes")
	os.MkdirAll(helixThemesDir, 0755)

	// Symlink the rendered Hoopoo theme so Helix tracks the active theme
	hoopooThemePath := filepath.Join(homeDir, ".config", "hoopoo", "current", "theme", "helix.toml")
	helixThemeLink := filepath.Join(helixThemesDir, "hoopoo.toml")

	// Remove existing symlink if present
	os.Remove(helixThemeLink)

	// Create symlink
	if err := os.Symlink(hoopooThemePath, helixThemeLink); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to create theme symlink: %v\n", err)
	}

	// Only seed a config.toml if the user does not already have one
	helixConfigPath := filepath.Join(homeDir, ".config", "helix", "config.toml")
	if _, err := os.Stat(helixConfigPath); os.IsNotExist(err) {
		configContent := `theme = "hoopoo"
`
		if err := os.WriteFile(helixConfigPath, []byte(configContent), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to write config.toml: %v\n", err)
		}
	}

	// Ensure the symlink target exists for users whose current theme predates this template
	if _, err := os.Stat(hoopooThemePath); os.IsNotExist(err) {
		fmt.Println("\nRefreshing Hoopoo theme...")
		cmd = exec.Command("hoopoo", "theme", "refresh")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Run()
	}

	// Arch-based distros ship Helix as 'helix' rather than the upstream 'hx'
	// Add alias if not already present
	bashrcPath := filepath.Join(homeDir, ".bashrc")
	bashrcContent, _ := os.ReadFile(bashrcPath)
	if !containsLine(string(bashrcContent), `alias hx="helix"`) {
		f, err := os.OpenFile(bashrcPath, os.O_APPEND|os.O_WRONLY, 0644)
		if err == nil {
			defer f.Close()
			f.WriteString(`alias hx="helix"` + "\n")
			fmt.Println("\nAdded 'hx' alias to .bashrc")
		}
	}

	fmt.Println("\nHelix installation complete!")
}

func containsLine(content, search string) bool {
	for _, line := range splitLines(content) {
		if line == search {
			return true
		}
	}
	return false
}

func splitLines(s string) []string {
	var lines []string
	current := ""
	for _, ch := range s {
		if ch == '\n' {
			lines = append(lines, current)
			current = ""
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}
