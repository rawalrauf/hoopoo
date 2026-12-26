// hoopoo:summary=Check whether all required commands are available.
// hoopoo:args=<command>...

package main

import (
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		os.Exit(0)
	}

	for _, cmd := range os.Args[1:] {
		if _, err := exec.LookPath(cmd); err != nil {
			os.Exit(1)
		}
	}

	os.Exit(0)
}
