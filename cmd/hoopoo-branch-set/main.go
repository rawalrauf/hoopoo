// hoopoo:summary=Set the branch for Hoopoo's git repository.
// hoopoo:group=branch
// hoopoo:name=set
// hoopoo:args=<master|dev>

package main

import (
	"fmt"
	"os"
	"os/exec"

	"hoopoo/pkg/system/paths"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo branch set [master|dev]")
		os.Exit(1)
	}

	branch := os.Args[1]
	if branch != "master" && branch != "dev" {
		fmt.Fprintf(os.Stderr, "Error: Invalid branch '%s'. Must be one of: master, dev\n", branch)
		os.Exit(1)
	}

	cmd := exec.Command("git", "-C", paths.Hoopoo(), "switch", branch)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}
