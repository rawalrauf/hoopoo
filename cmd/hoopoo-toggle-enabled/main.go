// hoopoo:summary=Check if a toggle is enabled (flag file exists)
// hoopoo:args=<flag-name>

package main

import (
	"fmt"
	"os"

	"hoopoo/pkg/toggle"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo toggle enabled <flag-name>")
		os.Exit(1)
	}

	if toggle.Enabled(os.Args[1]) {
		os.Exit(0)
	}
	os.Exit(1)
}
