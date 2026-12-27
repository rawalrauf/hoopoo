// hoopoo:summary=Reload mako configuration (used by the Hoopoo theme switching).

package cmd_restart_mako

import (
  "fmt"
  "os"

  "hoopoo/pkg/notification"
)

func Run(argv []string) {
  err := notification.ReloadMako()
  if err != nil {
    fmt.Fprintf(os.Stderr, "Error reloading mako: %v\n", err)
    os.Exit(1)
  }
}
