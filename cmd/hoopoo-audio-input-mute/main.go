// hoopoo:summary=Toggle microphone mute with hardware LED indicator.
// hoopoo:args=
// hoopoo:examples=hoopoo audio input mute

package cmd_audio_input_mute

import (
	"os/exec"
	"strings"

	"hoopoo/pkg/backlight/config"
)

func Run(argv []string) {
	exec.Command("wpctl", "set-mute", "@DEFAULT_AUDIO_SOURCE@", "toggle").Run()

	output, _ := exec.Command("pactl", "get-source-mute", "@DEFAULT_SOURCE@").Output()
	isMuted := strings.Contains(string(output), "yes")

	var osdMessage, osdIcon, ledValue string
	if isMuted {
		ledValue = "1"
		osdMessage = "Microphone muted"
		osdIcon = "microphone-sensitivity-muted-symbolic"
	} else {
		ledValue = "0"
		osdMessage = "Microphone on"
		osdIcon = "audio-input-microphone-symbolic"
	}

	cfg, err := config.Load()
	if err == nil && cfg.MicMuteLedPath != "" {
		exec.Command("brightnessctl", "--device=platform::micmute", "set", ledValue).Run()
	}

	exec.Command("hoopoo", "swayosd", "client", "--custom-message", osdMessage, "--custom-icon", osdIcon).Run()
}
