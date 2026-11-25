// hoopoo:summary=Apply resolution with confirmation (10sec timeout, revert if not confirmed)
// hoopoo:group=niri
// hoopoo:name=monitor resolution apply-with-confirm
// hoopoo:args=--output <name> --new <resolution> --current <resolution>

package main

import (
  "fmt"
  "os"
  "os/exec"
  "strings"

  "hoopoo/pkg/niri"
  "hoopoo/pkg/niri/config"
)

func main() {
  var outputName, newRes, currentRes string
  
  // Parse arguments
  for i := 1; i < len(os.Args); i++ {
    arg := os.Args[i]
    
    if strings.HasPrefix(arg, "--output=") {
      outputName = strings.TrimPrefix(arg, "--output=")
    } else if arg == "--output" && i+1 < len(os.Args) {
      outputName = os.Args[i+1]
      i++
    } else if strings.HasPrefix(arg, "--new=") {
      newRes = strings.TrimPrefix(arg, "--new=")
    } else if arg == "--new" && i+1 < len(os.Args) {
      newRes = os.Args[i+1]
      i++
    } else if strings.HasPrefix(arg, "--current=") {
      currentRes = strings.TrimPrefix(arg, "--current=")
    } else if arg == "--current" && i+1 < len(os.Args) {
      currentRes = os.Args[i+1]
      i++
    }
  }
  
  if outputName == "" || newRes == "" || currentRes == "" {
    fmt.Fprintln(os.Stderr, "Usage: --output <name> --new <resolution> --current <resolution>")
    os.Exit(1)
  }
  
  // Apply new resolution temporarily
  if err := niri.SetOutputMode(outputName, newRes); err != nil {
    exec.Command("hoopoo", "notification", "send", "-u", "low", "󰹑  Failed to apply resolution").Run()
    os.Exit(1)
  }
  
  // Use yad with progress bar and countdown
  script := `
    (
      for i in {0..100}; do
        echo $i
        echo "# Reverting in $((10 - i/10)) seconds... Click a button to decide now"
        sleep 0.1
      done
    ) | yad --progress \
      --title="Keep New Resolution?" \
      --text="Apply new resolution permanently?" \
      --button="Revert:1" \
      --button="Apply:0" \
      --width=400 \
      --center \
      --auto-close
    
    exit $?
  `
  
  yadCmd := exec.Command("bash", "-c", script)
  yadErr := yadCmd.Run()
  
  if yadErr == nil {
    // Apply button clicked (exit 0) - write to config file to make permanent
    if err := config.SetProperty("monitors.kdl", "output", outputName, "mode", newRes); err != nil {
      fmt.Fprintf(os.Stderr, "Failed to update config: %v\n", err)
    }
    exec.Command("hoopoo", "notification", "send", "-u", "low", fmt.Sprintf("󰹑  %s resolution applied: %s", outputName, newRes)).Run()
  } else {
    // Revert button clicked or timeout - go back to original resolution
    niri.SetOutputMode(outputName, currentRes)
    exec.Command("hoopoo", "notification", "send", "-u", "low", "󰹑  Resolution reverted").Run()
  }
}
