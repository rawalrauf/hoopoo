// hoopoo:summary=Ensure all default .desktop, web apps, TUIs, and npx wrappers are installed.

package cmd_refresh_applications

import (
	"os"
	"os/exec"
	"path/filepath"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	homeDir, _ := os.UserHomeDir()
	hoopooPath := paths.Hoopoo()

	iconsDir := filepath.Join(homeDir, ".local/share/icons/hicolor/512x512@2/apps")
	os.MkdirAll(iconsDir, 0755)

	iconSrcDir := filepath.Join(hoopooPath, "applications/icons")
	icons, _ := filepath.Glob(filepath.Join(iconSrcDir, "*.png"))
	for _, icon := range icons {
		dest := filepath.Join(iconsDir, filepath.Base(icon))
		exec.Command("cp", icon, dest).Run()
	}
	exec.Command("gtk-update-icon-cache", "-f", "-t", filepath.Join(homeDir, ".local/share/icons/hicolor")).Run()

	appsDir := filepath.Join(homeDir, ".local/share/applications")
	os.MkdirAll(appsDir, 0755)

	desktopSrc := filepath.Join(hoopooPath, "applications")
	desktops, _ := filepath.Glob(filepath.Join(desktopSrc, "*.desktop"))
	for _, desktop := range desktops {
		dest := filepath.Join(appsDir, filepath.Base(desktop))
		exec.Command("cp", desktop, dest).Run()
	}

	hiddenDesktops, _ := filepath.Glob(filepath.Join(desktopSrc, "hidden/*.desktop"))
	for _, desktop := range hiddenDesktops {
		dest := filepath.Join(appsDir, filepath.Base(desktop))
		exec.Command("cp", desktop, dest).Run()
	}

	if exec.Command("hoopoo", "cmd", "present", "foot").Run() == nil {
		footDesktop := filepath.Join(hoopooPath, "default/foot/foot.desktop")
		exec.Command("cp", footDesktop, filepath.Join(appsDir, "foot.desktop")).Run()
		exec.Command("hoopoo", "default", "terminal", "foot").Run()
	}

	exec.Command("bash", filepath.Join(hoopooPath, "install/packaging/icons.sh")).Run()
	exec.Command("bash", filepath.Join(hoopooPath, "install/packaging/webapps.sh")).Run()
	exec.Command("bash", filepath.Join(hoopooPath, "install/packaging/tuis.sh")).Run()
	exec.Command("bash", filepath.Join(hoopooPath, "install/packaging/npx.sh")).Run()

	exec.Command("update-desktop-database", appsDir).Run()
}
