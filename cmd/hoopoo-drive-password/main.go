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

	drivesWithInfo := getDrivesWithInfo(drives)
	drive := selectDrive(drivesWithInfo)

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

func getDrivesWithInfo(drives []string) []string {
	var drivesWithInfo []string
	for _, drive := range drives {
		info := getDriveInfo(drive)
		drivesWithInfo = append(drivesWithInfo, info)
	}
	return drivesWithInfo
}

func getDriveInfo(drive string) string {
	rootDriveCmd := exec.Command("lsblk", "-no", "PKNAME", drive)
	rootDriveOut, _ := rootDriveCmd.Output()
	rootDriveName := strings.Split(strings.TrimSpace(string(rootDriveOut)), "\n")[0]
	
	var rootDrive string
	if rootDriveName != "" {
		rootDrive = "/dev/" + rootDriveName
	} else {
		rootDrive = drive
	}

	sizeCmd := exec.Command("lsblk", "-dno", "SIZE", drive)
	sizeOut, _ := sizeCmd.Output()
	size := strings.TrimSpace(string(sizeOut))

	vendorCmd := exec.Command("lsblk", "-dno", "VENDOR", rootDrive)
	vendorOut, _ := vendorCmd.Output()
	vendor := strings.TrimSpace(string(vendorOut))

	modelCmd := exec.Command("lsblk", "-dno", "MODEL", rootDrive)
	modelOut, _ := modelCmd.Output()
	model := strings.TrimSpace(string(modelOut))

	var label string
	if vendor != "" && model != "" {
		if strings.Contains(model, vendor) {
			label = model
		} else {
			label = vendor + " " + model
		}
	} else if model != "" {
		label = model
	} else if vendor != "" {
		label = vendor
	}

	display := drive
	if size != "" {
		display += fmt.Sprintf(" (%s)", size)
	}
	if label != "" {
		display += fmt.Sprintf(" - %s", label)
	}

	return display
}

func selectDrive(drivesWithInfo []string) string {
	items := strings.Join(drivesWithInfo, "\n")
	cmd := exec.Command("gum", "choose", "--header", "Select encrypted drive")
	cmd.Stdin = strings.NewReader(items)
	cmd.Stdout = nil
	cmd.Stderr = os.Stderr
	
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	
	selected := strings.TrimSpace(string(out))
	parts := strings.Fields(selected)
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}
