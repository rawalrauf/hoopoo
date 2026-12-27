// hoopoo:summary=Apply an Hoopoo theme.
// hoopoo:args=<theme-name>
// hoopoo:examples=hoopoo theme list | hoopoo theme set "Tokyo Night"

package cmd_theme_set

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"hoopoo/pkg/system/process"
	"hoopoo/pkg/theme"
)

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		fmt.Println("Usage: hoopoo theme set <theme-name>")
		os.Exit(1)
	}

	themeName := theme.NormalizeThemeName(argv[0])

	if !theme.Exists(themeName) {
		fmt.Printf("Theme '%s' does not exist\n", themeName)
		os.Exit(1)
	}

	nextThemePath := theme.NextThemePath()
	os.RemoveAll(nextThemePath)
	os.MkdirAll(nextThemePath, 0755)

	theme.CopyDir(filepath.Join(theme.HoopooThemesPath(), themeName), nextThemePath)
	theme.CopyDir(filepath.Join(theme.UserThemesPath(), themeName), nextThemePath)

	colorsToml := filepath.Join(nextThemePath, "colors.toml")
	alacrittyToml := filepath.Join(nextThemePath, "alacritty.toml")
	if _, err := os.Stat(colorsToml); os.IsNotExist(err) {
		if _, err := os.Stat(alacrittyToml); err == nil {
			exec.Command("hoopoo", "theme", "colors", "from", "alacritty", nextThemePath).Run()
		}
	}

	exec.Command("hoopoo", "theme", "set", "templates").Run()

	currentThemePath := theme.CurrentThemePath()
	os.RemoveAll(currentThemePath)
	os.Rename(nextThemePath, currentThemePath)

	os.WriteFile(theme.CurrentThemeNamePath(), []byte(themeName), 0644)

	if os.Getenv("HOOPOO_THEME_SKIP_BACKGROUND") != "1" {
		exec.Command("hoopoo", "theme", "bg", "next").Run()
	}

	if process.IsRunning("waybar") {
		exec.Command("hoopoo", "restart", "waybar").Run()
	}
	exec.Command("hoopoo", "restart", "niri").Run()
	exec.Command("hoopoo", "restart", "swayosd").Run()
	exec.Command("hoopoo", "restart", "terminal").Run()
	exec.Command("hoopoo", "restart", "btop").Run()
	exec.Command("hoopoo", "restart", "opencode").Run()
	exec.Command("hoopoo", "restart", "mako").Run()
	exec.Command("hoopoo", "restart", "helix").Run()

	exec.Command("hoopoo", "theme", "set", "foot").Run()
	exec.Command("hoopoo", "theme", "set", "gnome").Run()
	exec.Command("hoopoo", "theme", "set", "browser").Run()
	exec.Command("hoopoo", "theme", "set", "vscode").Run()
	exec.Command("hoopoo", "theme", "set", "obsidian").Run()
	exec.Command("hoopoo", "theme", "set", "keyboard").Run()

	cmd := exec.Command("hoopoo", "hook", "theme-set", themeName)
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Run()
}
