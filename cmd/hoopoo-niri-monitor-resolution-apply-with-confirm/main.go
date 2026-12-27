// hoopoo:summary=Apply resolution with confirmation (10sec timeout, revert if not confirmed)
// hoopoo:group=niri
// hoopoo:name=monitor resolution apply-with-confirm
// hoopoo:args=--output <name> --new <resolution> --current <resolution>

package cmd_niri_monitor_resolution_apply_with_confirm

import (
  "fmt"
  "os"
  "os/exec"
  "strings"
  "time"

  "hoopoo/pkg/niri"
  "hoopoo/pkg/niri/config"
)

func Run(argv []string) {
  var outputName, newRes, currentRes string
  
  // Parse arguments
  for i := 1; i < (len(argv)+1); i++ {
    arg := argv[(i)-1]
    
    if strings.HasPrefix(arg, "--output=") {
      outputName = strings.TrimPrefix(arg, "--output=")
    } else if arg == "--output" && i+1 < (len(argv)+1) {
      outputName = argv[(i+1)-1]
      i++
    } else if strings.HasPrefix(arg, "--new=") {
      newRes = strings.TrimPrefix(arg, "--new=")
    } else if arg == "--new" && i+1 < (len(argv)+1) {
      newRes = argv[(i+1)-1]
      i++
    } else if strings.HasPrefix(arg, "--current=") {
      currentRes = strings.TrimPrefix(arg, "--current=")
    } else if arg == "--current" && i+1 < (len(argv)+1) {
      currentRes = argv[(i+1)-1]
      i++
    }
  }
  
  if outputName == "" || newRes == "" || currentRes == "" {
    fmt.Fprintln(os.Stderr, "Usage: --output <name> --new <resolution> --current <resolution>")
    os.Exit(1)
  }
  
  // Check if the new resolution is the same as current - skip if already applied
  if newRes == currentRes {
    displayRes := formatResolutionDisplay(newRes)
    exec.Command("hoopoo", "notification", "send", "-u", "low", fmt.Sprintf("󰹑  Already using %s", displayRes)).Run()
    os.Exit(0)
  }
  
  // Apply new resolution temporarily
  if err := niri.SetOutputMode(outputName, newRes); err != nil {
    exec.Command("hoopoo", "notification", "send", "-u", "low", "󰹑  Failed to apply resolution").Run()
    os.Exit(1)
  }
  
  // Format resolution for display: "1920x1080@60.008" → "1920x1080 @ 60Hz"
  displayRes := formatResolutionDisplay(newRes)
  
  // Show Qt confirmation dialog with 10-second timeout
  confirmCmd := exec.Command("hoopoo-qt", "confirm",
    "--title", "Keep New Resolution?",
    "--message", displayRes,
    "--icon", "󰹑",
    "--progress-time", "10",
    "--close-after", "10",
    "--ok-label", "Apply",
    "--cancel-label", "Revert",
  )
  
  confirmErr := confirmCmd.Run()
  
  if confirmErr == nil {
    // Apply button clicked (exit 0) - write to config file to make permanent
    if err := config.SetProperty("monitors.kdl", "output", outputName, "mode", newRes); err != nil {
      fmt.Fprintf(os.Stderr, "Failed to update config: %v\n", err)
    }
    exec.Command("hoopoo", "notification", "send", "-u", "low", fmt.Sprintf("󰹑  %s resolution applied: %s", outputName, displayRes)).Run()
  } else {
    // Revert button clicked or timeout - go back to original resolution
    niri.SetOutputMode(outputName, currentRes)
    
    // Wait 1.5 seconds for display to stabilize before showing notification
    time.Sleep(1500 * time.Millisecond)
    
    exec.Command("hoopoo", "notification", "send", "-u", "low", "󰹑  Resolution reverted").Run()
  }
}

// formatResolutionDisplay formats "1920x1080@60.008" to "1920x1080 @ 60Hz"
func formatResolutionDisplay(resolution string) string {
  parts := strings.Split(resolution, "@")
  if len(parts) != 2 {
    return resolution
  }
  
  // Parse refresh rate and round to nearest integer
  var refresh float64
  fmt.Sscanf(parts[1], "%f", &refresh)
  roundedRefresh := int(refresh + 0.5)
  
  return fmt.Sprintf("%s @ %dHz", parts[0], roundedRefresh)
}
