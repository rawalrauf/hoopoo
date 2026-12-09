// hoopoo:summary=Remove all installed TUI shortcuts.
// hoopoo:group=tui
// hoopoo:name=remove all

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	desktopDir := filepath.Join(os.Getenv("HOME"), ".local/share/applications")
	iconDir := filepath.Join(os.Getenv("HOME"), ".local/share/icons/hicolor/512x512@2/apps")

	// Find all TUI desktop files (org.hoopoo.*.desktop with TUI launchers)
	files, _ := filepath.Glob(filepath.Join(desktopDir, "org.hoopoo.*.desktop"))
	var tuiFiles []string

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		contentStr := string(content)

		// Only include TUIs (Exec contains hoopoo launch tui or legacy dashed format)
		if strings.Contains(contentStr, "hoopoo launch tui") ||
		   strings.Contains(contentStr, "hoopoo-launch-tui") ||
		   strings.Contains(contentStr, "hoopoo launch or focus tui") ||
		   strings.Contains(contentStr, "hoopoo-launch-or-focus-tui") {
			tuiFiles = append(tuiFiles, file)
		}
	}

	if len(tuiFiles) == 0 {
		fmt.Println("No TUIs found.")
		os.Exit(0)
	}

	// Remove all TUIs
	for _, file := range tuiFiles {
		// Read desktop file to get Name and Icon
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		contentStr := string(content)
		name := ""
		iconRef := ""

		for _, line := range strings.Split(contentStr, "\n") {
			if strings.HasPrefix(line, "Name=") {
				name = strings.TrimPrefix(line, "Name=")
			}
			if strings.HasPrefix(line, "Icon=") {
				iconRef = strings.TrimPrefix(line, "Icon=")
			}
		}

		// Remove desktop file
		os.Remove(file)

		// Remove icon if exists and not used by other apps
		if iconRef != "" {
			var iconFile string
			if filepath.IsAbs(iconRef) {
				iconFile = iconRef
			} else {
				iconFile = filepath.Join(iconDir, iconRef+".png")
			}

			// Check if any other desktop file uses this icon
			remaining := 0
			otherFiles, _ := filepath.Glob(filepath.Join(desktopDir, "*.desktop"))
			for _, otherFile := range otherFiles {
				if otherContent, err := os.ReadFile(otherFile); err == nil {
					if strings.Contains(string(otherContent), "Icon="+iconRef) {
						remaining++
						break
					}
				}
			}

			if remaining == 0 {
				os.Remove(iconFile)
			}
		}

		if name != "" {
			fmt.Printf("Removed %s\n", name)
		} else {
			fmt.Printf("Removed %s\n", strings.TrimSuffix(filepath.Base(file), ".desktop"))
		}
	}

	// Update desktop database
	exec.Command("update-desktop-database", desktopDir).Run()
	exec.Command("gtk-update-icon-cache", "-q", "-f", filepath.Join(os.Getenv("HOME"), ".local/share/icons/hicolor")).Run()

	fmt.Println("All TUIs removed.")
}
