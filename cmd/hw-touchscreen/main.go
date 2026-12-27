// hoopoo:summary=Check if a touchscreen or touch device is present

package cmd_hw_touchscreen

import (
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if hardware.HasTouchscreen() {
    os.Exit(0)
  }
  os.Exit(1)
}
