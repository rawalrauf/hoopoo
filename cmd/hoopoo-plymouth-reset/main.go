// hoopoo:summary=Restore the default Hoopoo Plymouth boot theme and SDDM login screen
// hoopoo:requires-sudo=true

package cmd_plymouth_reset

import (
	"os"
	"os/exec"
	"path/filepath"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	themeDir := "/usr/share/plymouth/themes/hoopoo"
	sourceDir := filepath.Join(paths.Hoopoo(), "default", "plymouth")

	files, err := filepath.Glob(filepath.Join(sourceDir, "*"))
	if err == nil {
		for _, file := range files {
			info, err := os.Stat(file)
			if err == nil && !info.IsDir() {
				dest := filepath.Join(themeDir, filepath.Base(file))
				exec.Command("sudo", "cp", file, dest).Run()
			}
		}
	}

	exec.Command("sudo", "plymouth-set-default-theme", "hoopoo").Run()

	checkCmd := exec.Command("hoopoo", "cmd", "present", "limine-mkinitcpio")
	if checkCmd.Run() == nil {
		initramfsCmd := exec.Command("sudo", "limine-mkinitcpio")
		initramfsCmd.Stdout = os.Stdout
		initramfsCmd.Stderr = os.Stderr
		initramfsCmd.Run()
	} else {
		initramfsCmd := exec.Command("sudo", "mkinitcpio", "-P")
		initramfsCmd.Stdout = os.Stdout
		initramfsCmd.Stderr = os.Stderr
		initramfsCmd.Run()
	}

	exec.Command("hoopoo", "refresh", "sddm").Run()
}
