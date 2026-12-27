// hoopoo:summary=Toggle Waybar visibility
// hoopoo:examples=hoopoo toggle waybar

package cmd_toggle_waybar

import (
	"os/exec"

	"hoopoo/pkg/system/process"
	"hoopoo/pkg/toggle"
)

func Run(argv []string) {
	if toggle.Enabled("waybar-off") {
		toggle.Clear("waybar-off")
	} else {
		toggle.Write("waybar-off", "")
	}

	if process.IsRunning("waybar") {
		process.Kill("waybar")
	} else {
		cmd := exec.Command("waybar")
		cmd.Start()
	}
}
