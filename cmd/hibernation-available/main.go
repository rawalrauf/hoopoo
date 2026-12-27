// hoopoo:summary=Check if hibernation is supported

package cmd_hibernation_available

import (
  "os"

  "hoopoo/pkg/system/power"
)

func Run(argv []string) {
  if power.IsHibernationAvailable() {
    os.Exit(0)
  }
  os.Exit(1)
}
