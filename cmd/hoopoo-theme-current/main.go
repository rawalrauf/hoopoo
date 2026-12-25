// hoopoo:summary=Show current theme.
// hoopoo:args=
// hoopoo:examples=hoopoo theme current

package main

import (
	"fmt"
	"os"
	"strings"

	"hoopoo/pkg/theme"
)

func main() {
	content, err := os.ReadFile(theme.CurrentThemeNamePath())
	if err != nil {
		fmt.Println("Unknown")
		return
	}
	
	themeName := strings.TrimSpace(string(content))
	fmt.Println(theme.FormatThemeName(themeName))
}
