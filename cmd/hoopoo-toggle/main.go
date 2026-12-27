// hoopoo:summary=Toggle Hoopoo features between enabled and disabled
// hoopoo:args=[--enabled-notification <text>] [--disabled-notification <text>] <flag-name>

package cmd_toggle

import (
	"fmt"
	"os"
	"os/exec"

	"hoopoo/pkg/toggle"
)

func Run(argv []string) {
	var enabledNotification, disabledNotification string
	args := argv

	for len(args) > 1 {
		switch args[0] {
		case "--enabled-notification":
			enabledNotification = args[1]
			args = args[2:]
		case "--disabled-notification":
			disabledNotification = args[1]
			args = args[2:]
		default:
			goto done
		}
	}
done:

	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo toggle [--enabled-notification <text>] [--disabled-notification <text>] <flag-name>")
		os.Exit(1)
	}

	flagName := args[0]

	if toggle.Enabled(flagName) {
		toggle.Clear(flagName)
		if disabledNotification != "" {
			exec.Command("hoopoo", "notification", "send", disabledNotification, "-u", "low").Run()
		}
	} else {
		toggle.Write(flagName, "")
		if enabledNotification != "" {
			exec.Command("hoopoo", "notification", "send", enabledNotification, "-u", "low").Run()
		}
	}
}
