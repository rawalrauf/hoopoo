// hoopoo:summary=Print the installed Hoopoo version

package cmd_version

import (
  "fmt"
  "os"

  "hoopoo/pkg/system/paths"
)

func Run(argv []string) {
  versionFile := paths.Hoopoo() + "/version"
  data, err := os.ReadFile(versionFile)
  if err != nil {
    fmt.Fprintf(os.Stderr, "Error reading version file: %v\n", err)
    os.Exit(1)
  }
  fmt.Print(string(data))
}
