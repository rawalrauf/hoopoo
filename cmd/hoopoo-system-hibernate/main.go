// hoopoo:summary=Hibernate the system without triggering hyprlock
// hoopoo:group=system
// hoopoo:name=hibernate
// hoopoo:examples=hoopoo system hibernate

package cmd_system_hibernate

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"

	"hoopoo/pkg/niri"
)

func Run(argv []string) {
	os.WriteFile("/tmp/hoopoo-hibernating", []byte{}, 0644)

	overlayCmd := exec.Command("hoopoo-qt", "hibernation")
	overlayCmd.Start()

	if overlayCmd.Process != nil {
		cleanupCmd := exec.Command("sh", "-c", "sleep 2 && kill "+strconv.Itoa(overlayCmd.Process.Pid))
		cleanupCmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		cleanupCmd.Start()
	}

	for i := 0; i < 40; i++ {
		if niri.LayerExists("hoopoo-hibernation-overlay") {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	exec.Command("systemctl", "hibernate").Run()
}
