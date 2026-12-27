// hoopoo:summary=Show current theme.
// hoopoo:args=
// hoopoo:examples=hoopoo theme current

package cmd_theme_current

import (
	"fmt"
	"os"
	"strings"

	"hoopoo/pkg/theme"
)

func Run(argv []string) {
	content, err := os.ReadFile(theme.CurrentThemeNamePath())
	if err != nil {
		fmt.Println("Unknown")
		return
	}
	
	themeName := strings.TrimSpace(string(content))
	fmt.Println(theme.FormatThemeName(themeName))
}
