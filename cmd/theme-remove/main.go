// hoopoo:summary=Remove a user-installed theme.
// hoopoo:args=[theme-name]
// hoopoo:examples=hoopoo theme remove "Tokyo Night"

package cmd_theme_remove

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	themeName := ""
	if (len(argv)+1) > 1 {
		themeName = argv[0]
	}

	themesDir := filepath.Join(paths.UserConfig(), "hoopoo/themes")

	if themeName == "" {
		themes, err := listUserThemes(themesDir)
		if err != nil || len(themes) == 0 {
			fmt.Fprintln(os.Stderr, "No custom themes installed.")
			os.Exit(1)
		}

		sort.Strings(themes)
		cmd := exec.Command("gum", "choose", "--header", "Remove custom theme")
		cmd.Args = append(cmd.Args, themes...)
		cmd.Stdin = os.Stdin
		cmd.Stderr = os.Stderr
		output, err := cmd.Output()
		if err != nil {
			os.Exit(0)
		}
		themeName = strings.TrimSpace(string(output))
	}

	if themeName == "" {
		os.Exit(1)
	}

	themePath := filepath.Join(themesDir, themeName)
	if _, err := os.Stat(themePath); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "error: theme '%s' not found\n", themeName)
		os.Exit(1)
	}

	if err := os.RemoveAll(themePath); err != nil {
		fmt.Fprintf(os.Stderr, "error removing theme: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n\033[32mTheme '%s' removed successfully.\033[0m\n", themeName)
}

func listUserThemes(themesDir string) ([]string, error) {
	entries, err := os.ReadDir(themesDir)
	if err != nil {
		return nil, err
	}

	var themes []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		themes = append(themes, entry.Name())
	}
	return themes, nil
}
