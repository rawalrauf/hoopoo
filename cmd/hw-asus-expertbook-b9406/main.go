// hoopoo:summary=Detect ASUS ExpertBook B9406 series laptops on Intel Panther Lake.

package cmd_hw_asus_expertbook_b9406

import (
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if hardware.MatchHardware("B9406") && hardware.IsIntelPantherLake() {
    os.Exit(0)
  }
  os.Exit(1)
}
