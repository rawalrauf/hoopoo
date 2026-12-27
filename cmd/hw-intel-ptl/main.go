// hoopoo:summary=Detect whether the computer has an Intel Panther Lake GPU.

package cmd_hw_intel_ptl

import (
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if hardware.IsIntelPantherLake() {
    os.Exit(0)
  }
  os.Exit(1)
}
