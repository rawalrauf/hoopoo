// hoopoo:summary=Reboot after closing application windows.
// hoopoo:examples=hoopoo reboot | hoopoo system reboot
// hoopoo:aliases=hoopoo reboot

package cmd_system_reboot

import (
	"os/exec"
	"syscall"
	"time"
)

func Run(argv []string) {
	exec.Command("hoopoo", "state", "clear", "re*-required").Run()

	cmd := exec.Command("bash", "-c", "sleep 2 && systemctl reboot --no-wall")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}
	cmd.Start()

	exec.Command("hoopoo", "niri", "window", "close", "all").Run()
	time.Sleep(1 * time.Second)
}
