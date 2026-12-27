// hoopoo:summary=Check if a touchpad or trackpad device is present

package cmd_hw_touchpad

import (
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if hardware.HasTouchpad() {
    os.Exit(0)
  }
  os.Exit(1)
}
