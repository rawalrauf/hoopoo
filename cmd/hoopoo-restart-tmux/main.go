// hoopoo:summary=Restart tmux if running with the latest configuration

package cmd_restart_tmux

import (
  "os/exec"
  "path/filepath"

  "hoopoo/pkg/system/paths"
  "hoopoo/pkg/system/process"
)

func Run(argv []string) {
  // Check if tmux is running
  if process.IsRunning("tmux") {
    configPath := filepath.Join(paths.UserConfig(), "tmux/tmux.conf")
    exec.Command("tmux", "source-file", configPath).Run()
  }
}
