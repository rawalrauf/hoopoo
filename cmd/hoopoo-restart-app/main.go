// hoopoo:summary=Restart an application by killing it and relaunching.
// hoopoo:args=<application-name> [application-args...]

package cmd_restart_app

import (
  "fmt"
  "os"
  "os/exec"
  "syscall"

  "hoopoo/pkg/system/process"
)

func Run(argv []string) {
  if (len(argv)+1) < 2 {
    fmt.Fprintln(os.Stderr, "Usage: hoopoo restart app <application-name> [application-args...]")
    os.Exit(1)
  }

  appName := argv[0]

  // Kill existing instances
  process.Kill(appName)

  // Relaunch application
  cmd := exec.Command(argv[0], argv[1:]...)
  cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
  cmd.Start()
}
