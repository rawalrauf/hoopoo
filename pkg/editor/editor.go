// Editor detection and configuration utilities
package editor

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hoopoo/pkg/notification"
)

type EditorInfo struct {
	Name    string
	Command string
	Glyph   string
}

var SupportedEditors = map[string]EditorInfo{
	"code":         {"VSCode", "code", ""},
	"cursor":       {"Cursor", "cursor", ""},
	"zed":          {"Zed", "zeditor", ""},
	"zeditor":      {"Zed", "zeditor", ""},
	"sublime_text": {"Sublime Text", "sublime_text", ""},
	"helix":        {"Helix", "helix", ""},
	"vim":          {"Vim", "vim", ""},
	"emacs":        {"Emacs", "emacs", ""},
	"nvim":         {"Neovim", "nvim", ""},
}

// GetDefaultName returns the current default editor command (e.g., "nvim", "code")
func GetDefaultName() string {
	uwsmConfig := filepath.Join(os.Getenv("HOME"), ".config", "uwsm", "default")
	data, err := os.ReadFile(uwsmConfig)
	if err != nil {
		return ""
	}

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "export EDITOR=") {
			return strings.TrimPrefix(line, "export EDITOR=")
		}
	}

	return ""
}

// SetDefault sets the default editor
func SetDefault(editorName string) error {
	editor, ok := SupportedEditors[editorName]
	if !ok {
		return nil // Invalid editor
	}

	uwsmConfig := filepath.Join(os.Getenv("HOME"), ".config", "uwsm", "default")

	// Read current config
	data, err := os.ReadFile(uwsmConfig)
	if err != nil {
		return err
	}

	// Replace EDITOR line
	lines := strings.Split(string(data), "\n")
	found := false
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "export EDITOR=") {
			lines[i] = "export EDITOR=" + editor.Command
			found = true
			break
		}
	}

	// If not found, append it
	if !found {
		lines = append(lines, "export EDITOR="+editor.Command)
	}

	// Write back
	newContent := strings.Join(lines, "\n")
	if err := os.WriteFile(uwsmConfig, []byte(newContent), 0644); err != nil {
		return err
	}

	// Set for current session
	os.Setenv("EDITOR", editor.Command)

	// Send notification
	notification.Send(notification.Options{
		Glyph:       editor.Glyph,
		Headline:    editor.Name + " is now the default editor",
		Description: "Effective after logging out",
		Urgency:     "low",
	})

	return nil
}
