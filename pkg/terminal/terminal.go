// Terminal detection and configuration utilities
package terminal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"hoopoo/pkg/notification"
	"hoopoo/pkg/system/env"
)

type TerminalInfo struct {
	Name      string
	DesktopID string
	Glyph     string
}

var SupportedTerminals = map[string]TerminalInfo{
	"alacritty": {"Alacritty", "Alacritty.desktop", ""},
	"foot":      {"Foot", "foot.desktop", ""},
	"ghostty":   {"Ghostty", "com.mitchellh.ghostty.desktop", ""},
	"kitty":     {"Kitty", "kitty.desktop", ""},
}

// GetDefaultName returns the current default terminal name (e.g., "foot", "kitty")
func GetDefaultName() string {
	configPath := filepath.Join(os.Getenv("HOME"), ".config", "xdg-terminals.list")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return ""
	}

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Map desktop ID back to terminal name
		for name, terminal := range SupportedTerminals {
			if terminal.DesktopID == line {
				return name
			}
		}

		// Unknown terminal, return raw desktop ID
		return line
	}

	return ""
}

// SetDefault sets the default terminal
func SetDefault(terminalName string) error {
	terminal, ok := SupportedTerminals[terminalName]
	if !ok {
		return nil // Invalid terminal
	}

	// Set TERMINAL environment variable
	env.Set("TERMINAL", terminal.DesktopID)

	configPath := filepath.Join(os.Getenv("HOME"), ".config", "xdg-terminals.list")

	// Write xdg-terminals.list (for xdg-terminal-exec compatibility)
	content := fmt.Sprintf(`# Terminal emulator preference order for xdg-terminal-exec
# The first found and valid terminal will be used
%s
`, terminal.DesktopID)

	os.MkdirAll(filepath.Dir(configPath), 0755)
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		return err
	}

	// Create Hoopoo terminal desktop entry
	appsDir := filepath.Join(os.Getenv("HOME"), ".local", "share", "applications")
	os.MkdirAll(appsDir, 0755)

	iconName := strings.TrimSuffix(terminal.DesktopID, ".desktop")
	desktopEntry := fmt.Sprintf(`[Desktop Entry]
Name=Hoopoo
Type=Application
Icon=%s
NoDisplay=true
`, iconName)

	desktopPath := filepath.Join(appsDir, "org.hoopoo.terminal.desktop")
	os.WriteFile(desktopPath, []byte(desktopEntry), 0644)

	// Send notification
	notification.Send(notification.Options{
		Glyph:    terminal.Glyph,
		Headline: terminal.Name + " is now the default terminal",
		Urgency:  "low",
	})

	return nil
}
