// hoopoo:summary=Overwrite the user config for hyprlock with the Hoopoo default.

package cmd_refresh_hyprlock

import (
  "os"
  "os/exec"
  "syscall"
)

func Run(argv []string) {
  cmd := exec.Command("hoopoo", "refresh", "config", "hypr/hyprlock.conf")
  cmd.Stdin = os.Stdin
  cmd.Stdout = os.Stdout
  cmd.Stderr = os.Stderr
  cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
  cmd.Run()
}
