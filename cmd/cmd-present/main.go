// hoopoo:summary=Check whether all required commands are available.
// hoopoo:args=<command>...

package cmd_cmd_present

import (
	"os"
	"os/exec"
)

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		os.Exit(0)
	}

	for _, cmd := range argv {
		if _, err := exec.LookPath(cmd); err != nil {
			os.Exit(1)
		}
	}

	os.Exit(0)
}
