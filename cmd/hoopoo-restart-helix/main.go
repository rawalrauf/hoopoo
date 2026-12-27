// hoopoo:summary=Reload Helix configuration

package cmd_restart_helix

import (
  "hoopoo/pkg/system/process"
)

func Run(argv []string) {
  // Check if helix is running
  if process.IsRunning("helix") {
    // Send SIGUSR1 to reload config
    process.SendSignal("USR1", "helix")
  }
}
