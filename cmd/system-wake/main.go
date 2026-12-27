// hoopoo:summary=Wake displays and restore brightness after idle
// hoopoo:group=system
// hoopoo:name=wake
// hoopoo:examples=hoopoo system wake

package cmd_system_wake

import (
	"os/exec"
)

func Run(argv []string) {
	exec.Command("hoopoo", "brightness", "display", "on").Run()
	exec.Command("hoopoo", "brightness", "keyboard", "restore").Run()
}
