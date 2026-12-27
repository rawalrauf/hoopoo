// hoopoo:summary=Detect keyboard backlight hardware and generate config.
// hoopoo:hidden=true

package cmd_kbd_backlight_detect

import (
	"fmt"
	"os"

	"hoopoo/pkg/backlight/config"
)

func Run(argv []string) {
	cfg, err := config.Detect()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := config.Write(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("Detected keyboard backlight: %s\n", cfg.Device)
	fmt.Printf("Tracker type: %s\n", cfg.TrackerType)
	if cfg.MicMuteLedPath != "" {
		fmt.Printf("Mic mute LED: found\n")
	}
	if cfg.SpeakerMuteLedPath != "" {
		fmt.Printf("Speaker mute LED: found\n")
	}
}
