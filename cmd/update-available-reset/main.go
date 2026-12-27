// hoopoo:summary=Ensure Waybar icon offering the available update is removed.

package cmd_update_available_reset

import (
	"hoopoo/pkg/system/process"
)

func Run(argv []string) {
	// Signal waybar to remove update icon (SIGRTMIN+7)
	process.SendSignal("RTMIN+7", "waybar")
}
