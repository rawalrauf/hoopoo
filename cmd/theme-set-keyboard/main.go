// hoopoo:summary=Apply the current theme keyboard color to supported keyboards.
// hoopoo:args=
// hoopoo:examples=hoopoo theme set keyboard
// hoopoo:hidden=true

package cmd_theme_set_keyboard

import (
	"os/exec"
)

func Run(argv []string) {
	exec.Command("hoopoo", "theme", "set", "keyboard", "asus", "rog").Run()
	exec.Command("hoopoo", "theme", "set", "keyboard", "f16").Run()
}
