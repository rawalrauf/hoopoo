// hoopoo:summary=Remove selected TUI desktop shortcuts.
// hoopoo:group=tui
// hoopoo:name=remove

package cmd_tui_remove

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

func Run(argv []string) {
	desktopDir := filepath.Join(os.Getenv("HOME"), ".local/share/applications")
	iconDir := filepath.Join(os.Getenv("HOME"), ".local/share/icons/hicolor/512x512@2/apps")

	// Find all TUI desktop files (org.hoopoo.*.desktop with hoopoo launch tui)
	tuis := make(map[string]string) // name -> app ID
	files, _ := filepath.Glob(filepath.Join(desktopDir, "org.hoopoo.*.desktop"))

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		contentStr := string(content)

		// Only include TUIs (Exec contains hoopoo launch tui or hoopoo launch or focus tui)
		if !strings.Contains(contentStr, "hoopoo launch tui") && !strings.Contains(contentStr, "hoopoo launch or focus tui") {
			continue
		}

		// Extract Name field
		name := ""
		for _, line := range strings.Split(contentStr, "\n") {
			if strings.HasPrefix(line, "Name=") {
				name = strings.TrimPrefix(line, "Name=")
				break
			}
		}

		appID := strings.TrimSuffix(filepath.Base(file), ".desktop")
		if name == "" {
			name = appID
		}

		tuis[name] = appID
	}

	if len(tuis) == 0 {
		fmt.Println("No TUIs to remove.")
		os.Exit(0)
	}

	// Sort names for display
	var names []string
	for name := range tuis {
		names = append(names, name)
	}
	sort.Strings(names)

	// Use gum choose for multi-select
	args := []string{"choose", "--no-limit", "--header", "Select TUI to remove...", "--selected-prefix", "✗ "}
	args = append(args, names...)

	gumCmd := exec.Command("gum", args...)
	gumCmd.Stderr = os.Stderr

	var out bytes.Buffer
	gumCmd.Stdout = &out

	if err := gumCmd.Run(); err != nil {
		os.Exit(0) // User cancelled
	}

	selected := strings.TrimSpace(out.String())
	if selected == "" {
		os.Exit(0)
	}

	// Convert selected names to app IDs
	var appIDs []string
	for _, name := range strings.Split(selected, "\n") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if appID, ok := tuis[name]; ok {
			appIDs = append(appIDs, appID)
		}
	}

	if len(appIDs) == 0 {
		os.Exit(0)
	}

	// Remove selected TUIs
	for _, appID := range appIDs {
		desktopFile := filepath.Join(desktopDir, appID+".desktop")

		// Read desktop file to get Name and Icon
		content, err := os.ReadFile(desktopFile)
		if err != nil {
			fmt.Printf("Warning: Could not read '%s'\n", appID)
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
		os.Remove(desktopFile)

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
			fmt.Printf("Removed %s\n", appID)
		}
	}

	// Update desktop database
	exec.Command("update-desktop-database", desktopDir).Run()
	exec.Command("gtk-update-icon-cache", "-q", "-f", filepath.Join(os.Getenv("HOME"), ".local/share/icons/hicolor")).Run()
}
