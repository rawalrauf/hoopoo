package cmd_drive_password

// hoopoo:summary=Change encryption password for LUKS-encrypted drive.
// hoopoo:requires-sudo=true

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func Run(argv []string) {
	drives := getEncryptedDrives()

	if len(drives) == 0 {
		fmt.Println("No encrypted drives available.")
		os.Exit(1)
	}

	// Use hoopoo-drive-select to get user selection
	cmd := exec.Command("hoopoo", "drive", "select")
	cmd.Args = append(cmd.Args, drives...)
	cmd.Stderr = os.Stderr

	out, err := cmd.Output()
	if err != nil {
		fmt.Println("No drive selected.")
		os.Exit(0)
	}

	drive := strings.TrimSpace(string(out))
	if drive == "" {
		fmt.Println("No drive selected.")
		os.Exit(0)
	}

	fmt.Printf("Changing encryption password for %s\n", drive)
	cryptCmd := exec.Command("sudo", "cryptsetup", "luksChangeKey", "--pbkdf", "argon2id", "--iter-time", "2000", drive)
	cryptCmd.Stdin = os.Stdin
	cryptCmd.Stdout = os.Stdout
	cryptCmd.Stderr = os.Stderr

	if err := cryptCmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Failed to change encryption password")
		os.Exit(1)
	}

	fmt.Printf("\nEncryption password updated successfully for %s\n", drive)
}

func getEncryptedDrives() []string {
	cmd := exec.Command("sh", "-c", "lsblk -nlo NAME,FSTYPE | grep crypto_LUKS | awk '{print \"/dev/\"$1}'")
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
