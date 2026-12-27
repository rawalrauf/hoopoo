// hoopoo:summary=Close all open windows

package cmd_niri_window_close_all

import (
  "hoopoo/pkg/niri"
)

func Run(argv []string) {
  // Switch to workspace 1
  niri.FocusWorkspace(1)

  // Get window list
  windows, err := niri.GetWindows()
  if err != nil {
    return
  }

  // Close each window
  for _, w := range windows {
    niri.CloseWindow(w.ID)
  }
}
