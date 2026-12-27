// hoopoo:summary=Launch a floating terminal with the Hoopoo presentation wrapper
// hoopoo:args=<command>

package cmd_launch_floating_terminal_with_presentation

import (
  "fmt"
  "os"
  "os/exec"
  "strings"
  "syscall"
)

func Run(argv []string) {
  if (len(argv)+1) < 2 {
    fmt.Fprintln(os.Stderr, "Usage: hoopoo launch floating terminal with presentation <command>")
    os.Exit(1)
  }

  // Join all args into a single command string
  cmdStr := strings.Join(argv, " ")

  // Build the bash wrapper command with parallel logo display
  // Logo and command start simultaneously - fzf wins the race ~80% of the time in kitty
  bashCmd := fmt.Sprintf("hoopoo show logo & %s; code=$?; wait; if (( code != 130 )); then hoopoo show done $code; fi", cmdStr)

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
