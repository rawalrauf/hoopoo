// hoopoo:summary=Lock the computer and turn off the display
// hoopoo:group=system
// hoopoo:name=lock
// hoopoo:examples=hoopoo system lock

package cmd_system_lock

import (
	"os"
	"os/exec"
	"syscall"
	"time"

	"hoopoo/pkg/system/process"
)

func Run(argv []string) {
	if process.IsRunning("keepassxc") {
		cmd := exec.Command("keepassxc", "--lock")
		cmd.Stdout = nil
		cmd.Stderr = nil
		cmd.Start()
	}

	if !process.IsRunning("hyprlock") {
		lockOnly := os.Getenv("HOOPOO_LOCK_ONLY") == "true"

		if lockOnly {
			cmd := exec.Command("hyprlock", "--immediate-render")
			cmd.Start()
			time.Sleep(1 * time.Second)
		} else {
			// For direct hyprlock via menu or keybind,
			// run hyprlock in subshell, then auto-restore brightness after unlock,
			// hoopoo system wake is blocked, until hyprlock is unlocked,
			// usefull incase idle sleep truns off monitor and backlight
			cmd := exec.Command("sh", "-c", "hyprlock --immediate-render; hoopoo system wake")
			cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
			cmd.Start()
		}
	}
}
