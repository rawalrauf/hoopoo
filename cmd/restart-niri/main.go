// hoopoo:summary=Reload the niri compositor configuration

package cmd_restart_niri

import (
  "fmt"
  "os"

  "hoopoo/pkg/niri"
)

func Run(argv []string) {
  err := niri.Reload()
  if err != nil {
    fmt.Fprintf(os.Stderr, "Error reloading niri: %v\n", err)
    os.Exit(1)
  }
}
