// hoopoo:summary=Apply the current theme keyboard color to ASUS ROG keyboards.
// hoopoo:args=
// hoopoo:examples=hoopoo theme set keyboard asus rog
// hoopoo:hidden=true

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hoopoo/pkg/system/paths"
)

func main() {
	if _, err := exec.LookPath("asusctl"); err != nil {
		return
	}

	themePath := filepath.Join(paths.UserConfig(), "hoopoo/current/theme/keyboard.rgb")
	content, err := os.ReadFile(themePath)
	if err != nil {
		return
	}

	color := strings.TrimSpace(string(content))
	color = strings.TrimPrefix(color, "#")

	exec.Command("asusctl", "aura", "effect", "static", "-c", color).Run()
}
