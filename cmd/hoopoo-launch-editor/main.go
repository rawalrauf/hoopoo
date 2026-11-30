// hoopoo:summary=Launch the default editor as determined by $EDITOR (or nvim if missing).
// hoopoo:args=<path>

package main

import (
  "os"
  "os/exec"
)

func main() {
  editor := os.Getenv("EDITOR")
  
  // Default to nvim if EDITOR not set
  if editor == "" || exec.Command("command", "-v", editor).Run() != nil {
    editor = "nvim"
  }

  // Check if editor is terminal-based
  terminalEditors := []string{"nvim", "vim", "nano", "micro", "hx", "helix", "fresh"}
  isTerminal := false
  for _, te := range terminalEditors {
    if editor == te {
      isTerminal = true
      break
    }
  }

  if isTerminal {
    // Launch in terminal and WAIT for it to close
    args := []string{"hoopoo", "launch", "tui", editor}
    args = append(args, os.Args[1:]...)
    
    cmd := exec.Command(args[0], args[1:]...)
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    // Don't use Setsid for terminal editors - we want to wait for them
    cmd.Run()
  } else {
    // Launch GUI editor and WAIT for it to close (like bash exec)
    args := []string{editor}
    args = append(args, os.Args[1:]...)
    
    cmd := exec.Command(args[0], args[1:]...)
    // Use Run() instead of Start() to wait for editor to close
    cmd.Run()
  }
}
