// hoopoo:summary=Select a drive from a list with info that includes space and brand. Used by hoopoo-drive-password.
// hoopoo:args=[drives...]

package cmd_drive_select

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func Run(argv []string) {
	var drives []string

	// If no arguments, get all drives
	if (len(argv)+1) == 1 {
		cmd := exec.Command("sh", "-c", "lsblk -dpno NAME | grep -E '/dev/(sd|hd|vd|nvme|mmcblk|xv)'")
		out, err := cmd.Output()
		if err != nil {
			os.Exit(1)
		}
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		for _, line := range lines {
			if line != "" {
				drives = append(drives, line)
			}
		}
	} else {
		// Use provided drives
		drives = argv
	}

	if len(drives) == 0 {
		fmt.Fprintln(os.Stderr, "No drives found")
		os.Exit(1)
	}

	// Get info for each drive using hoopoo-drive-info
	var drivesWithInfo []string
	for _, drive := range drives {
		cmd := exec.Command("hoopoo", "drive", "info", drive)
		out, err := cmd.Output()
		if err != nil {
			continue
		}
		info := strings.TrimSpace(string(out))
		if info != "" {
			drivesWithInfo = append(drivesWithInfo, info)
		}
	}

	if len(drivesWithInfo) == 0 {
		fmt.Fprintln(os.Stderr, "No drive information available")
		os.Exit(1)
	}

	// Use gum to select
	items := strings.Join(drivesWithInfo, "\n")
	cmd := exec.Command("gum", "choose", "--header", "Select drive")
	cmd.Stdin = strings.NewReader(items)
	cmd.Stderr = os.Stderr

	out, err := cmd.Output()
	if err != nil {
		os.Exit(1)
	}

	selected := strings.TrimSpace(string(out))
	parts := strings.Fields(selected)
	if len(parts) > 0 {
		fmt.Println(parts[0])
	}
}
