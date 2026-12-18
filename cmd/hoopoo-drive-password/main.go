package main

// hoopoo:summary=Change encryption password for LUKS-encrypted drive.
// hoopoo:requires-sudo=true

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	drives := getEncryptedDrives()
	
	if len(drives) == 0 {
		fmt.Println("No encrypted drives available.")
		os.Exit(1)
	}

	var drive string
	if len(drives) == 1 {
		drive = drives[0]
	} else {
		drive = selectDrive(drives)
	}

	if drive == "" {
		fmt.Println("No drive selected.")
		os.Exit(0)
	}

	fmt.Printf("Changing encryption password for %s\n", drive)
	cmd := exec.Command("sudo", "cryptsetup", "luksChangeKey", "--pbkdf", "argon2id", "--iter-time", "2000", drive)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()
}

func getEncryptedDrives() []string {
	cmd := exec.Command("blkid", "-t", "TYPE=crypto_LUKS", "-o", "device")
	out, err := cmd.Output()
	if err != nil {
		return nil
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var drives []string
	for _, line := range lines {
		if line != "" {
			drives = append(drives, line)
		}
	}
	return drives
}

func selectDrive(drives []string) string {
	items := strings.Join(drives, "\n")
	cmd := exec.Command("gum", "choose", "--header", "Select drive")
	cmd.Stdin = strings.NewReader(items)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
