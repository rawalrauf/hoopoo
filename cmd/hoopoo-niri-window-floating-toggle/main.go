package main

import (
	"os/exec"
	"syscall"

	"hoopoo/pkg/niri"
	"hoopoo/pkg/toggle"
)

const toggleFile = "window-floating-enabled.kdl"
const transparencyToggleFile = "transparency-disabled.kdl"

const kdlContent = `prefer-no-csd false
window-rule {
    open-floating true
}
`

func main() {

	// Get already running window list
	windows, err := niri.GetWindows()
	if err != nil {
		return
	}
	// Float each window
	for _, w := range windows {
		niri.FloatWindow(w.ID)
	}

	// Check if currently enabled
	isEnabled := exec.Command("hoopoo", "niri", "toggle", "enabled", toggleFile).Run() == nil

	if isEnabled {
		exec.Command("hoopoo", "niri", "toggle", "clear", toggleFile).Run()
		exec.Command("hoopoo", "notification", "send", "Window floating disabled").Run()
	} else {
		// Before enabling floating, ensure transparency is disabled, for performence issues
		transparencyDisabled := toggle.Enabled("niri/" + transparencyToggleFile)
		if !transparencyDisabled {
			// Call transparency toggle to disable it (creates opacity 1.0 rule)
			exec.Command("hoopoo", "niri", "window", "transparency", "toggle").Run()
		}

		// Now create floating toggle file
		niri.WriteState(toggleFile, kdlContent)
		exec.Command("hoopoo", "notification", "send", "Window floating enabled").Run()
	}

	// Restart niri
	cmd := exec.Command("hoopoo", "restart", "niri")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Run()
}
