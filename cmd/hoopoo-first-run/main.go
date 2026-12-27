// hoopoo:summary=Finish the installation of Hoopoo with items that can only be done after logging in.
// hoopoo:requires-sudo=true

package cmd_first_run

import (
	"os"
	"os/exec"
	"path/filepath"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	homeDir, _ := os.UserHomeDir()
	firstRunMarker := filepath.Join(homeDir, ".local/state/hoopoo/first-run.mode")

	if _, err := os.Stat(firstRunMarker); os.IsNotExist(err) {
		os.Exit(0)
	}

	os.Remove(firstRunMarker)

	hoopooPath := paths.Hoopoo()
	firstRunDir := filepath.Join(hoopooPath, "install/first-run")

	scripts := []string{
		"battery-monitor.sh",
		"cleanup-reboot-sudoers.sh",
		"firewall.sh",
		"dns-resolver.sh",
		"gnome-theme.sh",
		"swayosd.sh",
		"gtk-primary-paste.sh",
		"elephant.sh",
		"fcitx5.sh",
	}

	for _, script := range scripts {
		exec.Command("bash", filepath.Join(firstRunDir, script)).Run()
	}

	exec.Command("sudo", "rm", "-f", "/etc/sudoers.d/first-run").Run()

	exec.Command("bash", filepath.Join(firstRunDir, "welcome.sh")).Run()
}
