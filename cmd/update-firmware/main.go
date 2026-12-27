// hoopoo:summary=Update system firmware using fwupd.
// hoopoo:requires-sudo=true

package cmd_update_firmware

import (
	"fmt"
	"os"
	"os/exec"
)

func Run(argv []string) {
	fmt.Println("\033[32mUpdate Firmware\033[0m")

	if commandMissing("fwupdmgr") {
		fmt.Println("Installing fwupd...")
		cmd := exec.Command("hoopoo", "pkg", "add", "fwupd")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		cmd.Run()
	}

	installEFIBinary()

	fmt.Println("Refreshing firmware metadata...")
	refreshCmd := exec.Command("fwupdmgr", "refresh", "--force")
	refreshCmd.Stdout = os.Stdout
	refreshCmd.Stderr = os.Stderr
	refreshCmd.Run()

	fmt.Println("Updating firmware...")
	updateCmd := exec.Command("sudo", "fwupdmgr", "update")
	updateCmd.Stdout = os.Stdout
	updateCmd.Stderr = os.Stderr
	updateCmd.Stdin = os.Stdin
	updateCmd.Run()
}

func commandMissing(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err != nil
}

func installEFIBinary() {
	efiDir := "/sys/firmware/efi"
	efiBinary := "/usr/lib/fwupd/efi/fwupdx64.efi"

	if _, err := os.Stat(efiDir); err == nil {
		if _, err := os.Stat(efiBinary); err == nil {
			fmt.Println("Installing fwupd EFI binary...")
			cmd := exec.Command("sudo", "install", "-D", efiBinary, "/boot/EFI/arch/fwupdx64.efi")
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Run()
		}
	}
}
