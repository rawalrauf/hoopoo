// hoopoo:summary=Set the default terminal used by xdg-terminal-exec
// hoopoo:args=[alacritty|foot|ghostty|kitty]
// hoopoo:examples=hoopoo default terminal ghostty | hoopoo default terminal kitty

package main

import (
	"fmt"
	"os"

	"hoopoo/pkg/terminal"
)

func main() {
	// Get current terminal
	if len(os.Args) == 1 {
		fmt.Println(terminal.GetDefaultName())
		return
	}

	// Set terminal
	terminalName := os.Args[1]
	if _, ok := terminal.SupportedTerminals[terminalName]; !ok {
		fmt.Fprintf(os.Stderr, "Usage: hoopoo default terminal <alacritty|foot|ghostty|kitty>\n")
		os.Exit(1)
	}

	terminal.SetDefault(terminalName)
}
