// hoopoo:summary=Check if a niri toggle flag is currently disabled.
// hoopoo:args=<flag-name>

package cmd_niri_toggle_disabled

import (
  "fmt"
  "os"

  "hoopoo/pkg/niri"
)

func Run(argv []string) {
  if (len(argv)+1) < 2 {
    fmt.Fprintln(os.Stderr, "Usage: hoopoo niri toggle disabled <flag-name>")
    os.Exit(1)
  }

  if niri.StateDisabled(argv[0]) {
    os.Exit(0)
  }
  os.Exit(1)
}