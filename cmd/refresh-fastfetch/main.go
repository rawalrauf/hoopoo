// hoopoo:summary=Overwrite the user config for fastfetch with the Hoopoo default.

package cmd_refresh_fastfetch

import (
  "os"
  "os/exec"
  "syscall"
)

func Run(argv []string) {
  cmd := exec.Command("hoopoo", "refresh", "config", "fastfetch/config.jsonc")
  cmd.Stdin = os.Stdin
  cmd.Stdout = os.Stdout
  cmd.Stderr = os.Stderr
  cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
  cmd.Run()
}
