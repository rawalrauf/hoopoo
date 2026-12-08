// hoopoo:summary=Launch a floating terminal with the Hoopoo presentation wrapper
// hoopoo:args=<command>

package main

import (
  "fmt"
  "os"
  "os/exec"
  "strings"
  "syscall"
)

func main() {
  if len(os.Args) < 2 {
    fmt.Fprintln(os.Stderr, "Usage: hoopoo launch floating terminal with presentation <command>")
    os.Exit(1)
  }

  // Join all args into a single command string
  cmdStr := strings.Join(os.Args[1:], " ")

  // Build the bash wrapper command
  // Command runs first (fzf completes), then logo shows (no flash!), then show done
  bashCmd := fmt.Sprintf("%s; code=$?; hoopoo show logo; if (( code != 130 )); then hoopoo show done $code; fi", cmdStr)

  // Launch terminal with presentation wrapper
  termArgs := []string{
    "--app-id=org.hoopoo.terminal",
    "--title=Hoopoo",
    "-e",
    "bash",
    "-c",
    bashCmd,
  }

  cmd := exec.Command("xdg-terminal-exec", termArgs...)
  cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
  cmd.Start()
}
