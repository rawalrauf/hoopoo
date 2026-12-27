// hoopoo:summary=Set niri output resolution (mode)
// hoopoo:group=niri
// hoopoo:name=monitor resolution set
// hoopoo:args=--output <name> <resolution>

package cmd_niri_monitor_resolution_set

import (
  "fmt"
  "os"
  "os/exec"
  "strings"

  "hoopoo/pkg/niri"
  "hoopoo/pkg/niri/config"
)

func Run(argv []string) {
  var output string
  var resolution string
  
  // Parse arguments
  for i := 1; i < (len(argv)+1); i++ {
    arg := argv[(i)-1]
    
    if strings.HasPrefix(arg, "--output=") {
      output = strings.TrimPrefix(arg, "--output=")
    } else if arg == "--output" && i+1 < (len(argv)+1) {
      output = argv[(i+1)-1]
      i++
    } else if resolution == "" {
      resolution = arg
    }
  }
  
  if output == "" || resolution == "" {
    fmt.Fprintln(os.Stderr, "Usage: hoopoo niri monitor resolution set --output <name> <resolution>")
    os.Exit(1)
  }
  
  // Set the resolution via niri msg
  if err := niri.SetOutputMode(output, resolution); err != nil {
    exec.Command("hoopoo", "notification", "send", "-u", "low", "󰹑  Failed to set resolution").Run()
    os.Exit(1)
  }
  
  // Update config file
  if err := config.SetProperty("monitors.kdl", "output", output, "mode", resolution); err != nil {
    fmt.Fprintf(os.Stderr, "Failed to update config: %v\n", err)
  }
  
  exec.Command("hoopoo", "notification", "send", "-u", "low", fmt.Sprintf("󰹑  %s resolution set to %s", output, resolution)).Run()
}
