// hoopoo:summary=Shut down after closing application windows.
// hoopoo:examples=hoopoo shutdown | hoopoo system shutdown
// hoopoo:aliases=hoopoo shutdown

package cmd_system_shutdown

import (
	"os/exec"
	"syscall"
	"time"
)

func Run(argv []string) {
	exec.Command("hoopoo", "state", "clear", "re*-required").Run()

	cmd := exec.Command("bash", "-c", "sleep 2 && systemctl poweroff --no-wall")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}
	cmd.Start()

	exec.Command("hoopoo", "niri", "window", "close", "all").Run()
	time.Sleep(1 * time.Second)
}
