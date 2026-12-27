// hoopoo:summary=Returns true if a battery is present on the system.

package cmd_battery_present

import (
  "os"

  "hoopoo/pkg/battery"
)

func Run(argv []string) {
  if battery.IsPresent() {
    os.Exit(0)
  }
  os.Exit(1)
}
