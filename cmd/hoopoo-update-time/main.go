package cmd_update_time

// hoopoo:summary=Restart system time synchronization.
// hoopoo:requires-sudo=true

import (
	"fmt"
	"os"
	"os/exec"
)

func Run(argv []string) {
	fmt.Println("Updating time...")

	cmd := exec.Command("sudo", "systemctl", "restart", "systemd-timesyncd")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error restarting time sync: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Time updated successfully")
}
