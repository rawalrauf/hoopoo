package main

// hoopoo:summary=Show a fuzzy-finder TUI for picking new AUR packages to install.
// hoopoo:requires-sudo=true

import (
  "fmt"
  "os"

  "hoopoo/pkg/pkgmanager"
)

func main() {
  packages, err := pkgmanager.SelectAURWithFzf()
  if err != nil {
    fmt.Fprintf(os.Stderr, "error: %v\n", err)
    os.Exit(1)
  }

  if len(packages) == 0 {
    os.Exit(0)
  }

  if err := pkgmanager.InstallAUR(packages); err != nil {
    fmt.Fprintf(os.Stderr, "error installing AUR packages: %v\n", err)
    os.Exit(1)
  }
}
