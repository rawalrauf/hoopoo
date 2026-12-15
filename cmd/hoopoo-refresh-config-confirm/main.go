// hoopoo:summary=Show confirmation dialog before resetting config to defaults.
// hoopoo:args=<component-name>
// hoopoo:hidden=true

package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo refresh config confirm <component-name>")
		os.Exit(1)
	}

	componentName := os.Args[1]
	message := fmt.Sprintf("Reset %s config to defaults?", componentName)

	cmd := exec.Command("gum", "confirm", message)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		os.Exit(1) // User cancelled
	}
}
