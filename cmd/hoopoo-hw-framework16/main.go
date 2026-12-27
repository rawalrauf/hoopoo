// hoopoo:summary=Detect whether the computer is a Framework Laptop 16.

package cmd_hw_framework16

import (
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if hardware.IsFramework16() {
    os.Exit(0)
  }
  os.Exit(1)
}
