// hoopoo:summary=Set Wi-Fi power save mode on wireless interfaces.
// hoopoo:args=<on|off>

package cmd_wifi_powersave

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo wifi powersave <on|off>")
		os.Exit(1)
	}

	mode := argv[0]
	if mode != "on" && mode != "off" {
		fmt.Fprintf(os.Stderr, "Invalid mode: %s (must be on or off)\n", mode)
		os.Exit(1)
	}

	interfaces, err := filepath.Glob("/sys/class/net/*/wireless")
	if err != nil || len(interfaces) == 0 {
		os.Exit(0)
	}

	for _, path := range interfaces {
		iface := filepath.Base(filepath.Dir(path))
		exec.Command("iw", "dev", iface, "set", "power_save", mode).Run()
	}
}
