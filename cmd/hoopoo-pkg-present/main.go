// hoopoo:summary=Returns true if all of the named packages are installed on the system (or false if any of them are missing).
// hoopoo:args=<packages...>

package main

import (
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		os.Exit(1)
	}

	for _, pkg := range os.Args[1:] {
		cmd := exec.Command("pacman", "-Q", pkg)
		cmd.Stdout = nil
		cmd.Stderr = nil
		if err := cmd.Run(); err != nil {
			os.Exit(1)
		}
	}

	os.Exit(0)
}
