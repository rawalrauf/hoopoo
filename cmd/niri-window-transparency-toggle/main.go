// hoopoo:summary=Toggle window transparency on/off in niri

package cmd_niri_window_transparency_toggle

import (
	"os"
	"os/exec"
	"syscall"

	"hoopoo/pkg/niri"
	"hoopoo/pkg/toggle"
)

const toggleFile = "transparency-disabled.kdl"
const floatingToggleFile = "window-floating-enabled.kdl"

const kdlContent = `window-rule {
    opacity 1.0
    background-effect {
      blur false
    }
}`

func Run(argv []string) {
	// Check if currently disabled (inverted logic)
	isDisabled := exec.Command("hoopoo", "niri", "toggle", "enabled", toggleFile).Run() == nil

	if isDisabled {
		// User wants to ENABLE transparency (remove opacity 1.0 rule)
		// Check if floating mode is active
		floatingEnabled := toggle.Enabled("niri/" + floatingToggleFile)

		if floatingEnabled {
			// Warn user about performance impact
			cmd := exec.Command("hoopoo-qt", "confirm",
				"--title", "Enable Transparency?",
				"--message", "Enabling transparency in floating mode may cause performance issues with many windows.",
				"--icon", "",
				"--width", "450",
			)
			err := cmd.Run()

			// Exit code 0 = user clicked Apply/OK, non-zero = Cancel/timeout/close
			if err != nil {
				// User cancelled, exit without changing anything
				os.Exit(0)
			}
		}

		// User confirmed or floating not active, enable transparency
		exec.Command("hoopoo", "niri", "toggle", "clear", toggleFile).Run()
		exec.Command("hoopoo", "notification", "send", "  Window transparency enabled").Run()
	} else {
		// Disable transparency by creating toggle file
		niri.WriteState(toggleFile, kdlContent)
		exec.Command("hoopoo", "notification", "send", "  Window transparency disabled").Run()
	}

	// Restart niri
	cmd := exec.Command("hoopoo", "restart", "niri")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Run()
}
