// hoopoo:summary=Reload btop configuration (used by the Hoopoo theme switching).

package cmd_restart_btop

import (
  "hoopoo/pkg/system/process"
)

func Run(argv []string) {
  // Send SIGUSR2 to btop to reload config
  process.SendSignal("SIGUSR2", "btop")
}
