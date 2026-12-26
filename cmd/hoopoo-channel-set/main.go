// hoopoo:summary=Set the Hoopoo channel, which dictates what git branch and package repository is used.
// hoopoo:group=channel
// hoopoo:name=set
// hoopoo:args=<stable|dev>
// hoopoo:requires-sudo=true

package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo channel set [stable|dev]")
		os.Exit(1)
	}

	channel := os.Args[1]

	var branch, repo string
	switch channel {
	case "stable":
		branch = "master"
		repo = "stable"
	case "dev":
		branch = "dev"
		repo = "edge"
	default:
		fmt.Fprintf(os.Stderr, "Unknown channel: %s\n", channel)
		os.Exit(1)
	}

	// Set branch
	if err := exec.Command("hoopoo", "branch", "set", branch).Run(); err != nil {
		os.Exit(1)
	}

	// Refresh pacman
	if err := exec.Command("hoopoo", "refresh", "pacman", repo).Run(); err != nil {
		os.Exit(1)
	}

	// Run update
	if err := exec.Command("hoopoo", "update", "-y").Run(); err != nil {
		os.Exit(1)
	}
}
