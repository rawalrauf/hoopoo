// hoopoo:summary=Display the Hoopoo logo in the terminal using green color.

package cmd_show_logo

import (
  "fmt"
  "os"
  "path/filepath"

  "hoopoo/pkg/system/paths"
)

func Run(argv []string) {
  // Clear screen first
  fmt.Print("\033[H\033[2J")

  // Read logo file
  logoPath := filepath.Join(paths.Hoopoo(), "logo.txt")
  logo, err := os.ReadFile(logoPath)
  if err != nil {
    fmt.Fprintf(os.Stderr, "error: failed to read logo: %v\n", err)
    os.Exit(1)
  }

  // Print logo in green
  fmt.Print("\033[32m")
  fmt.Print(string(logo))
  fmt.Print("\033[0m\n")
}
