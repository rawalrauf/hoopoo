// hoopoo:summary=Print drive information such as size, model, and mount details.
// hoopoo:args=<drive>

package cmd_drive_info

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo drive info <drive>")
		os.Exit(1)
	}

	drive := argv[0]
	info := getDriveInfo(drive)
	fmt.Println(info)
}

func getDriveInfo(drive string) string {
	// Find the root drive in case we are looking at partitions
	rootDriveCmd := exec.Command("lsblk", "-no", "PKNAME", drive)
	rootDriveOut, _ := rootDriveCmd.Output()
	rootDriveName := strings.Split(strings.TrimSpace(string(rootDriveOut)), "\n")[0]
	
	var rootDrive string
	if rootDriveName != "" {
		rootDrive = "/dev/" + rootDriveName
	} else {
		rootDrive = drive
	}

	// Get basic disk information
	sizeCmd := exec.Command("lsblk", "-dno", "SIZE", drive)
	sizeOut, _ := sizeCmd.Output()
	size := strings.TrimSpace(string(sizeOut))

	vendorCmd := exec.Command("lsblk", "-dno", "VENDOR", rootDrive)
	vendorOut, _ := vendorCmd.Output()
	vendor := strings.TrimSpace(string(vendorOut))

	modelCmd := exec.Command("lsblk", "-dno", "MODEL", rootDrive)
	modelOut, _ := modelCmd.Output()
	model := strings.TrimSpace(string(modelOut))

	// Combine vendor and model, avoiding duplication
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

	// Format display string
	display := drive
	if size != "" {
		display += fmt.Sprintf(" (%s)", size)
	}
	if label != "" {
		display += fmt.Sprintf(" - %s", label)
	}

	// Append compact partition summary
	partSummaryCmd := exec.Command("sh", "-c", 
		fmt.Sprintf("lsblk -nro TYPE,NAME,FSTYPE,MOUNTPOINT %s 2>/dev/null | awk '$1==\"part\" { printf \"%%s%%s%%s\", s, ($3==\"\"?\"unknown\":$3), ($4==\"\"?\"\":\"(\"$4\")\"); s=\", \" }'", rootDrive))
	partSummaryOut, _ := partSummaryCmd.Output()
	partSummary := strings.TrimSpace(string(partSummaryOut))
	
	if partSummary != "" {
		display += fmt.Sprintf(" [%s]", partSummary)
	}

	return display
}
