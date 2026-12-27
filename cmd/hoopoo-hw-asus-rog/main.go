// hoopoo:summary=Detect whether the computer is an Asus ROG machine.

package cmd_hw_asus_rog

import (
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if hardware.IsAsusROG() {
    os.Exit(0)
  }
  os.Exit(1)
}
