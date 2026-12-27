// hoopoo:summary=Set niri output transform (rotation)
// hoopoo:group=niri
// hoopoo:name=monitor transform set
// hoopoo:args=--output <name> <transform>

package cmd_niri_monitor_transform_set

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
  var transform string
  
  // Parse arguments
  for i := 1; i < (len(argv)+1); i++ {
    arg := argv[(i)-1]
    
    if strings.HasPrefix(arg, "--output=") {
      output = strings.TrimPrefix(arg, "--output=")
    } else if arg == "--output" && i+1 < (len(argv)+1) {
      output = argv[(i+1)-1]
      i++
    } else if transform == "" {
      transform = arg
    }
  }
  
  if output == "" || transform == "" {
    fmt.Fprintln(os.Stderr, "Usage: hoopoo niri monitor transform set --output <name> <transform>")
    os.Exit(1)
  }
  
  // Set the transform via niri msg
  if err := niri.SetOutputTransform(output, transform); err != nil {
    exec.Command("hoopoo", "notification", "send", "-u", "low", "󰑴  Failed to set transform").Run()
    os.Exit(1)
  }
  
  // Update config file
  if err := config.SetProperty("monitors.kdl", "output", output, "transform", transform); err != nil {
    fmt.Fprintf(os.Stderr, "Failed to update config: %v\n", err)
  }
  
  exec.Command("hoopoo", "notification", "send", "-u", "low", fmt.Sprintf("󰑴  %s transform set to %s", output, transform)).Run()
}
