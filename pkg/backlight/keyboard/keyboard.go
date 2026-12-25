// Keyboard backlight brightness control.
package keyboard

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"hoopoo/pkg/backlight/config"
	"hoopoo/pkg/system/paths"
)

func GetDevice() (string, error) {
	cfg, err := config.Load()
	if err != nil {
		cfg, err = config.Detect()
		if err != nil {
			return "", err
		}
		config.Write(cfg)
	}
	return cfg.Device, nil
}

func GetBrightness() (int, error) {
	cfg, err := config.Load()
	if err != nil {
		cfg, err = config.Detect()
		if err != nil {
			return 0, err
		}
		config.Write(cfg)
	}

	data, err := os.ReadFile(cfg.BrightnessPath)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(data)))
}

func GetMaxBrightness() (int, error) {
	cfg, err := config.Load()
	if err != nil {
		cfg, err = config.Detect()
		if err != nil {
			return 0, err
		}
		config.Write(cfg)
	}

	data, err := os.ReadFile(cfg.MaxBrightnessPath)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(data)))
}

func GetDeviceName() (string, error) {
	cfg, err := config.Load()
	if err != nil {
		cfg, err = config.Detect()
		if err != nil {
			return "", err
		}
		config.Write(cfg)
	}
	return cfg.Device, nil
}

func IsInotifyEnabled() bool {
	cfg, err := config.Load()
	if err != nil {
		return false
	}
	return cfg.TrackerType == "inotify"
}

func CalculateStep(maxBrightness int) int {
	step := maxBrightness / 10
	if step < 1 {
		return 1
	}
	return step
}

func CalculateNewBrightness(current, max, step int, direction string) int {
	switch direction {
	case "up":
		new := current + step
		if new > max {
			return max
		}
		return new
	case "down":
		new := current - step
		if new < 0 {
			return 0
		}
		return new
	case "cycle":
		new := current + step
		if new > max {
			return 0
		}
		return new
	default:
		return current
	}
}

func StateFile() string {
	return filepath.Join(paths.State(), "kbd-brightness")
}

func TrackerFile() string {
	return filepath.Join(paths.Runtime(), "hoopoo", "kbd-brightness-tracker")
}

func ReadStateFile(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	value := strings.TrimSpace(string(data))
	level, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid brightness value: %s", value)
	}
	return level, nil
}

var cachedStateDir string

func WriteStateFile(path string, level int) error {
	if cachedStateDir == "" {
		cachedStateDir = filepath.Dir(path)
		if err := os.MkdirAll(cachedStateDir, 0755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, []byte(strconv.Itoa(level)), 0644)
}

var cachedLockDir string

func LockFile(path string) (*os.File, error) {
	lockPath := path + ".lock"

	if cachedLockDir == "" {
		cachedLockDir = filepath.Dir(lockPath)
		if err := os.MkdirAll(cachedLockDir, 0755); err != nil {
			return nil, err
		}
	}

	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}

	return f, nil
}
