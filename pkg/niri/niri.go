// Niri compositor core utilities

package niri

import (
	"os/exec"
	"strconv"
	"strings"
)

// Reload reloads the niri configuration
func Reload() error {
	return exec.Command("niri", "msg", "action", "load-config-file").Run()
}

// FocusWorkspace focuses a workspace by number
func FocusWorkspace(num int) error {
	return exec.Command("niri", "msg", "action", "focus-workspace", strconv.Itoa(num)).Run()
}

// LayerExists checks if a layer with the given namespace exists
func LayerExists(namespace string) bool {
	cmd := exec.Command("niri", "msg", "layers")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "Namespace:") && strings.Contains(line, `"`+namespace+`"`) {
			return true
		}
	}

	return false
}
