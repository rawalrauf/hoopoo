// hoopoo:summary=Returns the battery percentage remaining as an integer.

package cmd_battery_remaining

import (
  "fmt"
  "os"

  "hoopoo/pkg/battery"
)

func Run(argv []string) {
  capacity, err := battery.CombinedCapacity()
  if err != nil {
    os.Exit(1)
  }

  fmt.Println(capacity)
}
