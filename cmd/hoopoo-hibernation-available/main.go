// hoopoo:summary=Check if hibernation is supported

package main

import (
  "os"

  "hoopoo/pkg/system/power"
)

func main() {
  if power.IsHibernationAvailable() {
    os.Exit(0)
  }
  os.Exit(1)
}
