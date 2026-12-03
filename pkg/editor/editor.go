// Editor detection and configuration utilities
package editor

import (
	"hoopoo/pkg/notification"
	"hoopoo/pkg/system/env"
)

type EditorInfo struct {
	Name    string
	Command string
	Glyph   string
}

var SupportedEditors = map[string]EditorInfo{
	"code":         {"VSCode", "code", ""},
	"cursor":       {"Cursor", "cursor", ""},
	"zed":          {"Zed", "zeditor", ""},
	"zeditor":      {"Zed", "zeditor", ""},
	"sublime_text": {"Sublime Text", "sublime_text", ""},
	"helix":        {"Helix", "helix", ""},
	"vim":          {"Vim", "vim", ""},
	"emacs":        {"Emacs", "emacs", ""},
	"nvim":         {"Neovim", "nvim", ""},
}

// GetDefaultName returns the current default editor command (e.g., "nvim", "code")
func GetDefaultName() string {
	command := env.Get("EDITOR")
	if command == "" {
		return "nvim"
	}

	// Map command back to editor name
	for name, info := range SupportedEditors {
		if info.Command == command {
			return name
		}
	}

	return command
}

// SetDefault sets the default editor
func SetDefault(editorName string) error {
	editor, ok := SupportedEditors[editorName]
	if !ok {
		return nil // Invalid editor
	}

	// Set EDITOR environment variable
	env.Set("EDITOR", editor.Command)

	// Send notification
	notification.Send(notification.Options{
		Glyph:       editor.Glyph,
		Headline:    editor.Name + " is now the default editor",
		Description: "Active immediately",
		Urgency:     "low",
	})

	return nil
}
