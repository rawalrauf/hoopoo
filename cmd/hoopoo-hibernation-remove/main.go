// hoopoo:summary=Remove hibernation setup including swap and boot resume settings
// hoopoo:requires-sudo=true

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func main() {
	mkinitcpioConf := "/etc/mkinitcpio.conf.d/hoopoo_resume.conf"

	// Check if hibernation is configured
	if !fileExists(mkinitcpioConf) {
		fmt.Println("Hibernation is not set up")
		os.Exit(0)
	}

	data, err := os.ReadFile(mkinitcpioConf)
	if err != nil || !strings.Contains(string(data), "HOOKS+=(resume)") {
		fmt.Println("Hibernation is not set up")
		os.Exit(0)
	}

	if !confirm("Remove hibernation setup?") {
		os.Exit(0)
	}

	swapSubvolume := "/swap"
	swapFile := swapSubvolume + "/swapfile"

	// Disable swap if active
	if swapEnabled(swapFile) {
		fmt.Printf("Disabling swap on %s\n", swapFile)
		exec.Command("sudo", "swapoff", swapFile).Run()
	}

	// Remove swapfile
	if fileExists(swapFile) {
		fmt.Println("Removing swapfile")
		exec.Command("sudo", "rm", swapFile).Run()
	}

	// Remove swap subvolume
	if btrfsSubvolumeExists(swapSubvolume) {
		fmt.Printf("Removing Btrfs subvolume %s\n", swapSubvolume)
		exec.Command("sudo", "btrfs", "subvolume", "delete", swapSubvolume).Run()
	}

	// Remove fstab entry
	if fstabContains(swapFile) {
		fmt.Println("Removing swapfile from /etc/fstab")
		backupFstab()
		exec.Command("sudo", "sed", "-i", fmt.Sprintf(`\|%s|d`, swapFile), "/etc/fstab").Run()
		exec.Command("sudo", "sed", "-i", `/^# Btrfs swapfile for system hibernation$/d`, "/etc/fstab").Run()
	}

	// Remove suspend-then-hibernate configuration
	fmt.Println("Removing suspend-then-hibernate configuration")
	exec.Command("sudo", "rm", "-f", "/etc/systemd/logind.conf.d/lid.conf").Run()
	exec.Command("sudo", "rm", "-f", "/etc/systemd/sleep.conf.d/hibernate.conf").Run()

	// Remove mkinitcpio resume hook
	fmt.Println("Removing resume hook")
	exec.Command("sudo", "rm", mkinitcpioConf).Run()

	// Remove kernel parameter drop-ins
	exec.Command("sudo", "rm", "-f", "/etc/limine-entry-tool.d/resume.conf").Run()
	exec.Command("sudo", "rm", "-f", "/etc/limine-entry-tool.d/rtc-alarm.conf").Run()

	fmt.Println("Regenerating initramfs...")
	exec.Command("sudo", "limine-mkinitcpio").Run()

	fmt.Println("Hibernation removed")
}

// Helper functions

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func btrfsSubvolumeExists(path string) bool {
	cmd := exec.Command("sudo", "btrfs", "subvolume", "show", path)
	return cmd.Run() == nil
}

func fstabContains(text string) bool {
	data, err := os.ReadFile("/etc/fstab")
	if err != nil {
		return false
	}
	return strings.Contains(string(data), text)
}

func backupFstab() {
	timestamp := time.Now().Format("20060102150405")
	exec.Command("sudo", "cp", "-a", "/etc/fstab", "/etc/fstab."+timestamp+".back").Run()
}

func swapEnabled(path string) bool {
	cmd := exec.Command("swapon", "--show")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), path)
}

func confirm(message string) bool {
	cmd := exec.Command("gum", "confirm", message)
	return cmd.Run() == nil
}
