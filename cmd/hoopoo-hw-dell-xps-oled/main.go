// hoopoo:summary=Match Dell XPS systems with LG OLED panel on Intel Panther Lake (Xe3) GPU.

package cmd_hw_dell_xps_oled

import (
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if hardware.IsDellXPSOLED() {
    os.Exit(0)
  }
  os.Exit(1)
}
