// hoopoo:summary=Track keyboard backlight changes via inotify (event-driven).
// hoopoo:hidden=true

package main

import (
	"os"

	"github.com/fsnotify/fsnotify"
	"hoopoo/pkg/backlight/config"
	"hoopoo/pkg/backlight/keyboard"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		os.Exit(1)
	}

	if cfg.TrackerType != "inotify" || cfg.HwChangedPath == "" {
		os.Exit(1)
	}

	trackerFile := keyboard.TrackerFile()

	current, err := keyboard.GetBrightness()
	if err != nil {
		os.Exit(1)
	}

	if err := keyboard.WriteStateFile(trackerFile, current); err != nil {
		os.Exit(1)
	}
	lastValue := current

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		os.Exit(1)
	}
	defer watcher.Close()

	if err := watcher.Add(cfg.HwChangedPath); err != nil {
		os.Exit(1)
	}

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			if event.Op&fsnotify.Write == fsnotify.Write {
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
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			_ = err
		}
	}
}
