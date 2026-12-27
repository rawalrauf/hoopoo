// hoopoo:summary=Restart Waybar
// hoopoo:examples=hoopoo restart waybar

package cmd_restart_waybar

import (
  "os/exec"
  "syscall"

  "hoopoo/pkg/system/process"
)

func Run(argv []string) {
  // Kill waybar with SIGKILL
  process.KillForce("waybar")

  // Relaunch waybar
  cmd := exec.Command("waybar")
  cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
  cmd.Start()
}
