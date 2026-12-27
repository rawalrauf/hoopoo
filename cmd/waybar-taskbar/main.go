// hoopoo:summary=List Niri windows with their resolved icon paths.

package cmd_waybar_taskbar

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Window represents a Niri window
type Window struct {
	ID     uint64 `json:"id"`
	AppID  string `json:"app_id"`
	Title  string `json:"title"`
	IsFocused bool `json:"is_focused"`
}

// getWindows queries niri for all windows
func getWindows() ([]Window, error) {
	cmd := exec.Command("niri", "msg", "-j", "windows")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to query niri windows: %w", err)
	}

	var windows []Window
	if err := json.Unmarshal(output, &windows); err != nil {
		return nil, fmt.Errorf("failed to parse niri windows: %w", err)
	}

	return windows, nil
}

// findDesktopFile searches for .desktop file by app_id
func findDesktopFile(appID string) string {
	if appID == "" {
		return ""
	}

	// Search paths (XDG data dirs)
	searchDirs := []string{
		filepath.Join(os.Getenv("HOME"), ".local/share/applications"),
		"/usr/local/share/applications",
		"/usr/share/applications",
	}

	// Try exact match and case-insensitive
	suffixes := []string{
		appID + ".desktop",
		strings.ToLower(appID) + ".desktop",
	}

	for _, dir := range searchDirs {
		for _, suffix := range suffixes {
			// Try direct file
			path := filepath.Join(dir, suffix)
			if _, err := os.Stat(path); err == nil {
				return path
			}

			// Try suffix search (catches cases like footclient → org.codeberg.dnkl.footclient.desktop)
			matches, _ := filepath.Glob(filepath.Join(dir, "*"+suffix))
			if len(matches) > 0 {
				return matches[0]
			}
		}
	}

	return ""
}

// getIconFromDesktopFile extracts Icon= field from .desktop file
func getIconFromDesktopFile(desktopFile string) string {
	data, err := os.ReadFile(desktopFile)
	if err != nil {
		return ""
	}

	lines := strings.Split(string(data), "\n")
	inDesktopEntry := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "[Desktop Entry]" {
			inDesktopEntry = true
			continue
		}

		if strings.HasPrefix(line, "[") {
			inDesktopEntry = false
			continue
		}

		if inDesktopEntry && strings.HasPrefix(line, "Icon=") {
			return strings.TrimPrefix(line, "Icon=")
		}
	}

	return ""
}

// findIconPath resolves app_id to icon file path
func findIconPath(appID string) string {
	// 1. Try desktop file
	desktopFile := findDesktopFile(appID)
	if desktopFile != "" {
		iconName := getIconFromDesktopFile(desktopFile)
		if iconName != "" {
			// If icon name is absolute path, return it
			if strings.HasPrefix(iconName, "/") {
				return iconName
			}

			// Otherwise search icon theme
			return findIconInTheme(iconName)
		}
	}

	// 2. Try app_id directly as icon name
	iconPath := findIconInTheme(appID)
	if iconPath != "" {
		return iconPath
	}

	// 3. Try app_id-desktop
	iconPath = findIconInTheme(appID + "-desktop")
	if iconPath != "" {
		return iconPath
	}

	// 4. Try first word before space or dash
	if idx := strings.IndexAny(appID, " -"); idx > 0 {
		firstWord := strings.ToLower(appID[:idx])
		iconPath = findIconInTheme(firstWord)
		if iconPath != "" {
			return iconPath
		}
	}

	return ""
}

// findIconInTheme searches for icon in icon theme directories
func findIconInTheme(iconName string) string {
	iconDirs := []string{
		filepath.Join(os.Getenv("HOME"), ".local/share/icons"),
		"/usr/share/icons/hicolor",
		"/usr/share/pixmaps",
	}

	// Prefer SVG, then PNG
	extensions := []string{".svg", ".png"}

	for _, dir := range iconDirs {
		for _, ext := range extensions {
			targetName := iconName + ext
			var foundPath string

			// Walk directory tree to find icon
			filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
				if err != nil || foundPath != "" {
					return nil
				}
				if !info.IsDir() && strings.HasSuffix(path, targetName) {
					foundPath = path
				}
				return nil
			})

			if foundPath != "" {
				return foundPath
			}
		}
	}

	return ""
}

func Run(argv []string) {
	windows, err := getWindows()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// For now, just print all windows and their icon paths
	fmt.Println("=== Niri Windows with Icons ===")
	for _, win := range windows {
		iconPath := findIconPath(win.AppID)
		focused := ""
		if win.IsFocused {
			focused = " [FOCUSED]"
		}

		if iconPath != "" {
			fmt.Printf("%-20s %s%s\n", win.AppID, iconPath, focused)
		} else {
			fmt.Printf("%-20s (no icon found)%s\n", win.AppID, focused)
		}
	}
}
