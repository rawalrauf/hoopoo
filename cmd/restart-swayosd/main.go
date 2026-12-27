// hoopoo:summary=Restart the SwayOSD server

package cmd_restart_swayosd

import (
  "hoopoo/pkg/system/process"
  "hoopoo/pkg/system/systemd"
)

func Run(argv []string) {
  // Daemon reload
  systemd.DaemonReload()
  
  // Stop service (ignore errors)
  systemd.Stop("swayosd-server.service")
  
  // Kill any remaining processes
  process.Kill("swayosd-server")
  
  // Reset failed state
  systemd.ResetFailed("swayosd-server.service")
  
  // Enable and start service
  systemd.EnableNow("swayosd-server.service")
}
