// hoopoo:summary=Check whether any required commands are missing.
// hoopoo:args=<command>...

package main

import (
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		os.Exit(1)
	}

	for _, cmd := range os.Args[1:] {
		if _, err := exec.LookPath(cmd); err != nil {
			os.Exit(0)
		}
	}

	os.Exit(1)
}
