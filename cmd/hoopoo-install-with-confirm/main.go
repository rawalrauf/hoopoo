package main

// hoopoo:summary=Install helper that prompts for confirmation before running a command.
// hoopoo:args=<item-name> <command...>
// hoopoo:hidden=true

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo install with-confirm <item-name> <command...>")
		os.Exit(1)
	}

	itemName := os.Args[1]
	command := os.Args[2:]

	// Ask for confirmation
	confirmCmd := exec.Command("gum", "confirm", fmt.Sprintf("Install %s?", itemName))
	confirmCmd.Stdin = os.Stdin
	confirmCmd.Stdout = os.Stdout
	confirmCmd.Stderr = os.Stderr
	if confirmCmd.Run() != nil {
		os.Exit(0) // User cancelled
	}

	// Run the actual command
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}
