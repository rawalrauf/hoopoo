// hoopoo:summary=Track keyboard backlight changes via polling (universal fallback).
// hoopoo:hidden=true

package cmd_kbd_track_polling

import (
	"os"
	"time"

	"hoopoo/pkg/backlight/config"
	"hoopoo/pkg/backlight/keyboard"
)

func Run(argv []string) {
	cfg, err := config.Load()
	if err != nil {
		os.Exit(0)
	}

	if cfg.TrackerType != "polling" {
		os.Exit(0)
	}

	trackerFile := keyboard.TrackerFile()

	current, _ := keyboard.GetBrightness()
	keyboard.WriteStateFile(trackerFile, current)
	lastValue := current

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		current, err := keyboard.GetBrightness()
		if err != nil {
			continue
		}

		if current == lastValue {
			continue
		}

		if err := keyboard.WriteStateFile(trackerFile, current); err == nil {
			lastValue = current
		}
	}
}
