// hoopoo:summary=Check whether any required commands are missing.
// hoopoo:args=<command>...

package cmd_cmd_missing

import (
	"os"
	"os/exec"
)

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		os.Exit(1)
	}

	for _, cmd := range argv {
		if _, err := exec.LookPath(cmd); err != nil {
			os.Exit(0)
		}
	}

	os.Exit(1)
}
