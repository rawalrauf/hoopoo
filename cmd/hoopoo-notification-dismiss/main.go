// hoopoo:summary=Dismiss a mako notification on the basis of its summary. Used by the first-run notifications to dismiss them after clicking for action.
// hoopoo:args=<summary>

package cmd_notification_dismiss

import (
  "fmt"
  "os"

  "hoopoo/pkg/notification"
)

func Run(argv []string) {
  if (len(argv)+1) < 2 {
    fmt.Fprintln(os.Stderr, "Usage: hoopoo notification dismiss <summary>")
    os.Exit(1)
  }

  err := notification.Dismiss(argv[0])
  if err != nil {
    fmt.Fprintf(os.Stderr, "Error dismissing notification: %v\n", err)
    os.Exit(1)
  }
}
