// hoopoo:summary=Regenerate keyboard backlight hardware configuration.
// hoopoo:args=

package cmd_kbd_backlight_regenerate_config

import (
	"fmt"
	"os"

	"hoopoo/pkg/backlight/config"
)

func Run(argv []string) {
	cfg, err := config.Detect()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if err := config.Write(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Keyboard backlight configuration regenerated:\n")
	fmt.Printf("  Device: %s\n", cfg.Device)
	fmt.Printf("  Tracker: %s\n", cfg.TrackerType)
	if cfg.MicMuteLedPath != "" {
		fmt.Printf("  Mic mute LED: detected\n")
	}
	if cfg.SpeakerMuteLedPath != "" {
		fmt.Printf("  Speaker mute LED: detected\n")
	}
	fmt.Printf("\nConfig written to: %s\n", config.ConfigPath())
}
