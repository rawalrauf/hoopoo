// hoopoo:summary=Wrapper for swayosd-client that targets the currently focused monitor.
// hoopoo:args=<swayosd-client-args...>

package cmd_swayosd_client

import (
	"os"
	"os/exec"

	"hoopoo/pkg/niri"
)

func Run(argv []string) {
	outputName, err := niri.GetFocusedOutput()
	if err != nil {
		os.Exit(1)
	}

	args := []string{"--monitor", outputName}
	args = append(args, argv...)

	cmd := exec.Command("swayosd-client", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}
