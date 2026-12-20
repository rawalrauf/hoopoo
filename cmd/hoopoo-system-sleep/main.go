// hoopoo:summary=Turn off keyboard backlight and lock the screen before system sleep
// hoopoo:group=system
// hoopoo:name=sleep
// hoopoo:examples=hoopoo system sleep

package main

import (
	"os"
	"os/exec"
)

func main() {
	exec.Command("hoopoo", "brightness", "keyboard", "off").Run()

	if _, err := os.Stat("/tmp/hoopoo-hibernating"); err == nil {
		os.Remove("/tmp/hoopoo-hibernating")
	} else {
		cmd := exec.Command("hoopoo", "system", "lock")
		cmd.Env = append(os.Environ(), "HOOPOO_LOCK_ONLY=true")
		cmd.Run()
	}
}
