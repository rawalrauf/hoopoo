// hoopoo:summary=Check if a toggle is enabled (flag file exists)
// hoopoo:args=<flag-name>

package cmd_toggle_enabled

import (
	"fmt"
	"os"

	"hoopoo/pkg/toggle"
)

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo toggle enabled <flag-name>")
		os.Exit(1)
	}

	if toggle.Enabled(argv[0]) {
		os.Exit(0)
	}
	os.Exit(1)
}
