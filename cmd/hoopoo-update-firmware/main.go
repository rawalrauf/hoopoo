package main

// hoopoo:summary=Update system firmware using fwupd.
// hoopoo:requires-sudo=true

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	fmt.Println("\033[32mUpdate Firmware\033[0m")

	if commandMissing("fwupdmgr") {
		fmt.Println("Installing fwupd...")
		exec.Command("hoopoo", "pkg", "install", "fwupd").Run()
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
			cmd.Run()
		}
	}
}
