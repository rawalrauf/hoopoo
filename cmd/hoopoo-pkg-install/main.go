package main

// hoopoo:summary=Show a fuzzy-finder TUI for picking new Arch and OPR packages to install.
// hoopoo:requires-sudo=true

import (
  "fmt"
  "os"

  "hoopoo/pkg/pkgmanager"
)

func main() {
  packages, err := pkgmanager.SelectPackagesWithFzf()
  if err != nil {
    fmt.Fprintf(os.Stderr, "error: %v\n", err)
    os.Exit(1)
  }

  if len(packages) == 0 {
    os.Exit(0)
  }

  if err := pkgmanager.InstallPackages(packages); err != nil {
    fmt.Fprintf(os.Stderr, "error installing packages: %v\n", err)
    os.Exit(1)
  }
}
