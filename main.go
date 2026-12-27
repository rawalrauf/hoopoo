//go:generate go run ./tools/genregistry

package main

import (
  "os"
  "path/filepath"

  "hoopoo/internal/dispatch"
)

func main() {
  binary := filepath.Base(os.Args[0])
  if binary != "hoopoo" && dispatch.RunByBinary(binary, os.Args[1:]) {
    return
  }
  os.Exit(dispatch.Run(os.Args[1:]))
}
