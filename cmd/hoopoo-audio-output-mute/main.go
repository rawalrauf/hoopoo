// hoopoo:summary=Toggle speaker/output mute with hardware LED indicator.
// hoopoo:args=
// hoopoo:examples=hoopoo audio output mute

// hoopoo:summary=Toggle speaker mute with hardware LED indicator.
// hoopoo:args=
// hoopoo:examples=hoopoo audio output mute

package main

import (
	"os/exec"
	"strings"

	"hoopoo/pkg/backlight/config"
)

func main() {
	output, _ := exec.Command("wpctl", "get-volume", "@DEFAULT_AUDIO_SINK@").Output()
	currentlyMuted := strings.Contains(string(output), "[MUTED]")

	newMuted := !currentlyMuted

	var ledValue string
	if newMuted {
		ledValue = "1"
	} else {
		ledValue = "0"
	}

	cfg, err := config.Load()
	if err == nil && cfg.SpeakerMuteLedPath != "" {
		exec.Command("brightnessctl", "--device=platform::mute", "set", ledValue).Run()
	}

	exec.Command("hoopoo", "swayosd", "client", "--output-volume", "mute-toggle").Run()
}

