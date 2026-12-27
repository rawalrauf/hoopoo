// hoopoo:summary=Detect whether the computer is a Microsoft Surface device.

package cmd_hw_surface

import (
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if hardware.IsSurface() {
    os.Exit(0)
  }
  os.Exit(1)
}
