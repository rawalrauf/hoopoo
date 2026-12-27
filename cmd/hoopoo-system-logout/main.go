// hoopoo:summary=Log out of the current session
// hoopoo:examples=hoopoo logout | hoopoo system logout
// hoopoo:aliases=hoopoo logout

package cmd_system_logout

import (
	"os/exec"
	"time"
)

func Run(argv []string) {
	exec.Command("hoopoo", "niri", "window", "close", "all").Run()

	time.Sleep(1 * time.Second)

	exec.Command("niri", "msg", "action", "quit", "--skip-confirmation").Run()
}
