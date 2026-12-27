// hoopoo:summary=Match against the computer's DMI product name or product family (case-insensitive).
// hoopoo:args=<pattern>

package cmd_hw_match

import (
  "fmt"
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if (len(argv)+1) < 2 {
    fmt.Fprintln(os.Stderr, "Usage: hoopoo hw match <pattern>")
    os.Exit(1)
  }

  if hardware.MatchHardware(argv[0]) {
    os.Exit(0)
  }
  os.Exit(1)
}
