// hoopoo:summary=List available themes.
// hoopoo:args=
// hoopoo:examples=hoopoo theme list | hoopoo theme set "Tokyo Night"

package cmd_theme_list

import (
	"fmt"
	"os"
	"sort"

	"hoopoo/pkg/theme"
)

func Run(argv []string) {
	seenThemes := make(map[string]bool)
	var themes []string

	if entries, err := os.ReadDir(theme.UserThemesPath()); err == nil {
		for _, entry := range entries {
			if entry.IsDir() || (entry.Type()&os.ModeSymlink != 0) {
				name := entry.Name()
				if !seenThemes[name] {
					themes = append(themes, name)
					seenThemes[name] = true
				}
			}
		}
	}

	if entries, err := os.ReadDir(theme.HoopooThemesPath()); err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				name := entry.Name()
				if !seenThemes[name] {
					themes = append(themes, name)
					seenThemes[name] = true
				}
			}
		}
	}

	sort.Strings(themes)

	for _, t := range themes {
		fmt.Println(theme.FormatThemeName(t))
	}
}
