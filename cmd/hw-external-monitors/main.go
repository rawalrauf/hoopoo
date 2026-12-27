// hoopoo:summary=Returns true when an external monitor is physically connected.

package cmd_hw_external_monitors

import (
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if hardware.HasExternalMonitors() {
    os.Exit(0)
  }
  os.Exit(1)
}
