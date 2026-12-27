// hoopoo:summary=Detect ASUS Zenbook UX5406AA series laptops on Intel Panther Lake.

package cmd_hw_asus_zenbook_ux5406aa

import (
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if hardware.MatchHardware("ux5406aa") && hardware.IsIntelPantherLake() {
    os.Exit(0)
  }
  os.Exit(1)
}
