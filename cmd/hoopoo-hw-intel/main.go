// hoopoo:summary=Detect whether the computer has an Intel CPU.

package cmd_hw_intel

import (
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if hardware.IsIntelCPU() {
    os.Exit(0)
  }
  os.Exit(1)
}
