// hoopoo:summary=Apply the current theme to GNOME color mode and icon settings.
// hoopoo:args=
// hoopoo:examples=hoopoo theme set gnome
// hoopoo:hidden=true

package cmd_theme_set_gnome

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	themeDir := filepath.Join(paths.UserConfig(), "hoopoo/current/theme")
	lightModePath := filepath.Join(themeDir, "light.mode")

	if _, err := os.Stat(lightModePath); err == nil {
		exec.Command("gsettings", "set", "org.gnome.desktop.interface", "color-scheme", "prefer-light").Run()
		exec.Command("gsettings", "set", "org.gnome.desktop.interface", "gtk-theme", "Adwaita").Run()
	} else {
		exec.Command("gsettings", "set", "org.gnome.desktop.interface", "color-scheme", "prefer-dark").Run()
		exec.Command("gsettings", "set", "org.gnome.desktop.interface", "gtk-theme", "Adwaita-dark").Run()
	}

	iconsThemePath := filepath.Join(themeDir, "icons.theme")
	if content, err := os.ReadFile(iconsThemePath); err == nil {
		iconTheme := strings.TrimSpace(string(content))
		exec.Command("gsettings", "set", "org.gnome.desktop.interface", "icon-theme", iconTheme).Run()
	} else {
		exec.Command("gsettings", "set", "org.gnome.desktop.interface", "icon-theme", "Yaru-blue").Run()
	}
}
