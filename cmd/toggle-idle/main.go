// hoopoo:summary=Toggle swayidle idle locking

package cmd_toggle_idle

import (
  "os/exec"
  "path/filepath"
  
  "hoopoo/pkg/system/paths"
  "hoopoo/pkg/system/process"
)

func Run(argv []string) {
  if process.IsRunning("swayidle") {
    // Stop idle locking
    process.KillByName("swayidle")
    exec.Command("hoopoo", "notification", "send",
      "-g", "󱫖",
      "Stop locking computer when idle",
      "-u", "low",
    ).Run()
  } else {
    // Start idle locking
    configPath := filepath.Join(paths.UserConfig(), "swayidle", "swayidle.conf")
    cmd := exec.Command("swayidle", "-w", "-C", configPath)
    cmd.Start()
    
    exec.Command("hoopoo", "notification", "send",
      "-g", "󱫖",
      "Now locking computer when idle",
      "-u", "low",
    ).Run()
  }
  
  // Update waybar
  process.SendSignal("RTMIN+9", "waybar")
}
