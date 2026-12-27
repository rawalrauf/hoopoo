// hoopoo:summary=Toggle suspend availability in the system menu

package cmd_toggle_suspend

import (
  "os/exec"
  
  "hoopoo/pkg/toggle"
)

func Run(argv []string) {
  if toggle.Enabled("suspend-off") {
    // Currently disabled, enable it
    toggle.Clear("suspend-off")
    exec.Command("hoopoo", "notification", "send",
      "-g", "󰒲",
      "Suspend now available in system menu",
      "-u", "low",
    ).Run()
  } else {
    // Currently enabled, disable it
    toggle.Write("suspend-off", "")
    exec.Command("hoopoo", "notification", "send",
      "-g", "󰒲",
      "Suspend removed from system menu",
      "-u", "low",
    ).Run()
  }
}
