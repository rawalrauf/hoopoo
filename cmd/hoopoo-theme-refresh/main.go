// hoopoo:summary=Refresh the current theme from its templates.
// hoopoo:args=
// hoopoo:examples=hoopoo theme refresh

package main

import (
	"os"
	"os/exec"
	"strings"

	"hoopoo/pkg/theme"
)

func main() {
	content, err := os.ReadFile(theme.CurrentThemeNamePath())
	if err != nil {
		return
	}

	themeName := strings.TrimSpace(string(content))

	cmd := exec.Command("hoopoo", "theme", "set", themeName)
	cmd.Env = append(os.Environ(), "HOOPOO_THEME_SKIP_BACKGROUND=1")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()
}
