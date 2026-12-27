// hoopoo:summary=Check if a niri toggle flag is currently enabled.
// hoopoo:args=<flag-name>

package cmd_niri_toggle_enabled

import (
  "fmt"
  "os"

  "hoopoo/pkg/niri"
)

func Run(argv []string) {
  if (len(argv)+1) < 2 {
    fmt.Fprintln(os.Stderr, "Usage: hoopoo niri toggle enabled <flag-name>")
    os.Exit(1)
  }

  if niri.StateEnabled(argv[0]) {
    os.Exit(0)
  }
  os.Exit(1)
}