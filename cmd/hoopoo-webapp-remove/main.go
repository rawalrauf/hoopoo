// hoopoo:summary=Remove web app desktop launchers.
// hoopoo:group=webapp
// hoopoo:name=remove

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	desktopDir := filepath.Join(os.Getenv("HOME"), ".local/share/applications")

	// Find all webapp desktop files
	webapps := make(map[string]string) // name -> file path
	files, _ := filepath.Glob(filepath.Join(desktopDir, "*.desktop"))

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

		// Only include webapps (Exec contains hoopoo-launch-webapp or hoopoo-webapp-handler)
		if !strings.Contains(contentStr, "hoopoo-launch-webapp") && !strings.Contains(contentStr, "hoopoo-webapp-handler") {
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

		if name == "" {
			name = strings.TrimSuffix(filepath.Base(file), ".desktop")
		}

		webapps[name] = file
	}

	if len(webapps) == 0 {
		fmt.Println("No web apps to remove.")
		os.Exit(1)
	}

	// Sort names for display
	var names []string
	for name := range webapps {
		names = append(names, name)
	}
	sort.Strings(names)

	// Use gum choose for multi-select
	args := []string{"choose", "--no-limit", "--header", "Select web app to remove...", "--selected-prefix", "✗ "}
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

	// Remove selected webapps
	for _, name := range strings.Split(selected, "\n") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}

		desktopFile := webapps[name]
		if desktopFile == "" {
			fmt.Printf("Warning: Could not find '%s'\n", name)
			continue
		}

		// Read desktop file to get Exec URL and Icon
		content, err := os.ReadFile(desktopFile)
		if err != nil {
			fmt.Printf("Warning: Could not read '%s'\n", name)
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
		}

		// Remove desktop file
		os.Remove(desktopFile)

		// Remove icon if exists
		if iconPath != "" && filepath.IsAbs(iconPath) {
			os.Remove(iconPath)
		}

		// Remove browser-specific desktop files
		if execURL != "" {
			appIDBase := urlToAppIDBase(execURL)
			browsers := []string{"chrome", "brave", "msedge", "opera", "vivaldi", "helium", "thorium"}
			for _, browser := range browsers {
				browserFile := filepath.Join(desktopDir, fmt.Sprintf("%s-%s-Default.desktop", browser, appIDBase))
				os.Remove(browserFile)
			}
		}

		fmt.Printf("Removed %s\n", name)
	}

	// Update desktop database
	exec.Command("update-desktop-database", desktopDir).Run()
	exec.Command("gtk-update-icon-cache", "-f", "-t", filepath.Join(os.Getenv("HOME"), ".local/share/icons/hicolor")).Run()

	// Show done message
	exec.Command("hoopoo", "show", "done").Run()
}

func urlToAppIDBase(url string) string {
	// Remove protocol
	stripped := strings.TrimPrefix(url, "http://")
	stripped = strings.TrimPrefix(stripped, "https://")
	stripped = strings.TrimSuffix(stripped, "/")

	if strings.Contains(stripped, "/") {
		parts := strings.SplitN(stripped, "/", 2)
		domain := parts[0]
		path := strings.TrimSuffix(parts[1], "/")
		path = strings.ReplaceAll(path, "/", "_")
		return domain + "__" + path
	}

	return stripped + "__"
}
