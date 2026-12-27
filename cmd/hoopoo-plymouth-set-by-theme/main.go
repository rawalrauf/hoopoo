// hoopoo:summary=Set the Plymouth boot theme from an Hoopoo theme
// hoopoo:args=<theme-name>
// hoopoo:requires-sudo=true

package cmd_plymouth_set_by_theme

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo plymouth set-by-theme <theme-name>")
		os.Exit(1)
	}

	theme := argv[0]

	userThemeDir := filepath.Join(paths.UserConfig(), "hoopoo", "themes", theme)
	var themeDir string
	if _, err := os.Stat(userThemeDir); err == nil {
		themeDir = userThemeDir
	} else {
		themeDir = filepath.Join(paths.Hoopoo(), "themes", theme)
	}

	colorsFile := filepath.Join(themeDir, "colors.toml")
	file, err := os.Open(colorsFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to read colors.toml: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	var bg, text, surface string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "background") {
			parts := strings.Split(line, `"`)
			if len(parts) >= 2 {
				bg = parts[1]
			}
		} else if strings.HasPrefix(line, "foreground") {
			parts := strings.Split(line, `"`)
			if len(parts) >= 2 {
				text = parts[1]
			}
		} else if strings.HasPrefix(line, "color0") {
			parts := strings.Split(line, `"`)
			if len(parts) >= 2 {
				surface = parts[1]
			}
		}
	}

	unlockPng := filepath.Join(themeDir, "unlock.png")
	
	cmd := exec.Command("hoopoo", "plymouth", "set", bg, text, unlockPng, surface)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}
