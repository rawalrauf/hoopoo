// hoopoo:summary=Show terminal confirmation dialog (gum) for install/remove/reset operations.
// hoopoo:args=<action> <subject>
// hoopoo:examples=hoopoo terminal confirm Install Go | hoopoo terminal confirm Remove "Brave Origin" | hoopoo terminal confirm Reset "Niri config to defaults"
// hoopoo:hidden=true

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo terminal confirm <action> <subject>")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Examples:")
		fmt.Fprintln(os.Stderr, "  hoopoo terminal confirm Install Go")
		fmt.Fprintln(os.Stderr, "  hoopoo terminal confirm Remove 'Brave Origin'")
		fmt.Fprintln(os.Stderr, "  hoopoo terminal confirm Reset 'Niri config to defaults'")
		os.Exit(1)
	}

	action := os.Args[1]
	subject := strings.Join(os.Args[2:], " ")
	message := fmt.Sprintf("%s %s?", action, subject)

	cmd := exec.Command("gum", "confirm", message)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		os.Exit(1) // User cancelled or error
	}
}
