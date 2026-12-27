// hoopoo:summary=Check if a hoopoo toggle flag is currently disabled
// hoopoo:group=toggle
// hoopoo:name=disabled
// hoopoo:args=<flag-name>

package cmd_toggle_disabled

import (
  "fmt"
  "os"

  "hoopoo/pkg/toggle"
)

func Run(argv []string) {
  if (len(argv)+1) < 2 {
    fmt.Fprintln(os.Stderr, "Usage: hoopoo toggle disabled <flag-name>")
    os.Exit(1)
  }

  if toggle.Disabled(argv[0]) {
    os.Exit(0)
  }
  os.Exit(1)
}