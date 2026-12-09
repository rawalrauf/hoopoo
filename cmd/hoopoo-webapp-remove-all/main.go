// hoopoo:summary=Remove all web apps installed via hoopoo webapp install.
// hoopoo:group=webapp
// hoopoo:name=remove all

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hoopoo/pkg/browser"
)

func main() {
	desktopDir := filepath.Join(os.Getenv("HOME"), ".local/share/applications")

	// Find all webapp desktop files
	files, _ := filepath.Glob(filepath.Join(desktopDir, "*.desktop"))
	var webappFiles []string

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		contentStr := string(content)

		// Skip NoDisplay=true entries
		if strings.Contains(contentStr, "NoDisplay=true") {
			continue
		}

		// Only include webapps (Exec contains hoopoo launch webapp or hoopoo webapp handler)
		// Also check legacy dashed format for existing installations
		if strings.Contains(contentStr, "hoopoo launch webapp") || 
		   strings.Contains(contentStr, "hoopoo-launch-webapp") ||
		   strings.Contains(contentStr, "hoopoo webapp handler") ||
		   strings.Contains(contentStr, "hoopoo-webapp-handler") {
			webappFiles = append(webappFiles, file)
		}
	}

	if len(webappFiles) == 0 {
		fmt.Println("No web apps found.")
		os.Exit(0)
	}

	// Remove all webapps
	for _, file := range webappFiles {
		appName := strings.TrimSuffix(filepath.Base(file), ".desktop")

		// Read desktop file to get Exec URL and Icon
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		contentStr := string(content)
		execURL := ""
		iconPath := ""

		for _, line := range strings.Split(contentStr, "\n") {
			if strings.HasPrefix(line, "Exec=") {
				parts := strings.Fields(strings.TrimPrefix(line, "Exec="))
				if len(parts) >= 2 {
					execURL = parts[1]
				}
			}
			if strings.HasPrefix(line, "Icon=") {
				iconPath = strings.TrimPrefix(line, "Icon=")
			}
			if strings.HasPrefix(line, "Name=") {
				appName = strings.TrimPrefix(line, "Name=")
			}
		}

		fmt.Printf("Removing: %s\n", appName)

		// Remove desktop file
		os.Remove(file)

		// Remove icon if exists
		if iconPath != "" && filepath.IsAbs(iconPath) {
			os.Remove(iconPath)
		}

		// Remove browser-specific desktop files
		if execURL != "" {
			appIDBase := browser.URLToAppIDBase(execURL)
			browsers := []string{"chrome", "brave", "msedge", "opera", "vivaldi", "helium", "thorium"}
			for _, browser := range browsers {
				browserFile := filepath.Join(desktopDir, fmt.Sprintf("%s-%s-Default.desktop", browser, appIDBase))
				os.Remove(browserFile)
			}
		}
	}

	// Update desktop database
	exec.Command("update-desktop-database", desktopDir).Run()
	exec.Command("gtk-update-icon-cache", "-f", "-t", filepath.Join(os.Getenv("HOME"), ".local/share/icons/hicolor")).Run()

	fmt.Println("All web apps removed.")
}
