// hoopoo:summary=Launch the default editor as determined by Hoopoo defaults.
// hoopoo:args=<path>

package cmd_launch_editor

import (
  "os"
  "os/exec"

  "hoopoo/pkg/editor"
)

func Run(argv []string) {
  // Get editor from Hoopoo defaults (uses pkg/system/env hybrid approach)
  editorName := editor.GetDefaultName()
  
  // Look up editor info
  editorInfo, ok := editor.SupportedEditors[editorName]
  if !ok {
    // Unknown editor, default to nvim
    editorInfo = editor.SupportedEditors["nvim"]
  }
  
  editorCmd := editorInfo.Command

  // Check if editor is terminal-based
  terminalEditors := []string{"nvim", "vim", "nano", "micro", "hx", "helix", "fresh"}
  isTerminal := false
  for _, te := range terminalEditors {
    if editorCmd == te {
      isTerminal = true
      break
    }
  }

  if isTerminal {
    // Launch in terminal and WAIT for it to close
    args := []string{"hoopoo", "launch", "tui", editorCmd}
    args = append(args, argv...)
    
    cmd := exec.Command(args[0], args[1:]...)
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    cmd.Run()
  } else {
    // Launch GUI editor and WAIT for it to close
    args := []string{editorCmd}
    args = append(args, argv...)
    
    cmd := exec.Command(args[0], args[1:]...)
    cmd.Run()
  }
}
