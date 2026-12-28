package dispatch

import (
  "errors"
  "fmt"
  "os"
  "os/exec"
  "path/filepath"
)

func runQt(args []string) int {
  path := findQtBinary()
  if path == "" {
    fmt.Fprintln(os.Stderr, "hoopoo-qt binary not found")
    return 127
  }

  cmd := exec.Command(path, args...)
  cmd.Stdin = os.Stdin
  cmd.Stdout = os.Stdout
  cmd.Stderr = os.Stderr

  err := cmd.Run()
  if err == nil {
    return 0
  }
  var exitErr *exec.ExitError
  if errors.As(err, &exitErr) {
    return exitErr.ExitCode()
  }
  fmt.Fprintf(os.Stderr, "failed to run hoopoo-qt: %v\n", err)
  return 1
}

func findQtBinary() string {
  exe, err := os.Executable()
  if err == nil {
    candidate := filepath.Join(filepath.Dir(exe), "hoopoo-qt")
    if info, statErr := os.Stat(candidate); statErr == nil && !info.IsDir() {
      return candidate
    }
  }

  path, err := exec.LookPath("hoopoo-qt")
  if err != nil {
    return ""
  }
  return path
}
