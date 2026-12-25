package config

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hoopoo/pkg/system/paths"
)

type Config struct {
	Device             string
	BrightnessPath     string
	MaxBrightnessPath  string
	HwChangedPath      string
	TrackerType        string
	MicMuteLedPath     string
	SpeakerMuteLedPath string
}

var cachedConfig *Config
var configLoaded bool

func ConfigPath() string {
	return filepath.Join(paths.State(), "kbd-backlight-config")
}

func Load() (*Config, error) {
	if configLoaded {
		return cachedConfig, nil
	}

	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.Trim(strings.TrimSpace(parts[1]), `"`)

		switch key {
		case "device":
			cfg.Device = value
		case "brightness_path":
			cfg.BrightnessPath = value
		case "max_brightness_path":
			cfg.MaxBrightnessPath = value
		case "hw_changed_path":
			cfg.HwChangedPath = value
		case "tracker_type":
			cfg.TrackerType = value
		case "micmute_led_path":
			cfg.MicMuteLedPath = value
		case "speakermute_led_path":
			cfg.SpeakerMuteLedPath = value
		}
	}

	if cfg.Device == "" || cfg.BrightnessPath == "" {
		return nil, fmt.Errorf("invalid config: missing required fields")
	}

	cachedConfig = cfg
	configLoaded = true
	return cfg, nil
}

func Write(cfg *Config) error {
	dir := filepath.Dir(ConfigPath())
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	content := fmt.Sprintf(`# Keyboard backlight configuration (auto-generated)
device=%s
brightness_path=%s
max_brightness_path=%s
hw_changed_path=%s
tracker_type=%s
micmute_led_path=%s
speakermute_led_path=%s
`,
		cfg.Device,
		cfg.BrightnessPath,
		cfg.MaxBrightnessPath,
		cfg.HwChangedPath,
		cfg.TrackerType,
		cfg.MicMuteLedPath,
		cfg.SpeakerMuteLedPath,
	)

	return os.WriteFile(ConfigPath(), []byte(content), 0644)
}

func Detect() (*Config, error) {
	cfg := &Config{}

	cmd := exec.Command("sh", "-c",
		"find /sys/class/leds /sys/class/backlight -maxdepth 1 -type l -name '*kbd_backlight*' 2>/dev/null | head -1")
	output, err := cmd.Output()
	if err != nil || len(output) == 0 {
		return nil, fmt.Errorf("no keyboard backlight device found")
	}

	deviceDir := strings.TrimSpace(string(output))
	cfg.Device = filepath.Base(deviceDir)

	cfg.BrightnessPath = filepath.Join(deviceDir, "brightness")
	cfg.MaxBrightnessPath = filepath.Join(deviceDir, "max_brightness")
	hwChangedPath := filepath.Join(deviceDir, "brightness_hw_changed")

	if _, err := os.Stat(cfg.BrightnessPath); err != nil {
		return nil, fmt.Errorf("brightness file not found")
	}

	if _, err := os.Stat(hwChangedPath); err == nil {
		cfg.HwChangedPath = hwChangedPath
		cfg.TrackerType = "inotify"
	} else {
		cfg.TrackerType = "polling"
	}

	cfg.MicMuteLedPath = detectLED("*micmute*")
	cfg.SpeakerMuteLedPath = detectLEDExcluding("*::mute", "micmute")

	return cfg, nil
}

func detectLED(pattern string) string {
	cmd := exec.Command("sh", "-c",
		"find /sys/class/leds -maxdepth 1 -type l -name '"+pattern+"' 2>/dev/null | head -1")
	output, err := cmd.Output()
	if err != nil || len(output) == 0 {
		return ""
	}

	ledDir := strings.TrimSpace(string(output))
	brightnessPath := filepath.Join(ledDir, "brightness")

	if _, err := os.Stat(brightnessPath); err == nil {
		return brightnessPath
	}
	return ""
}

func detectLEDExcluding(pattern, exclude string) string {
	cmd := exec.Command("sh", "-c",
		"find /sys/class/leds -maxdepth 1 -type l -name '"+pattern+"' 2>/dev/null | grep -v "+exclude+" | head -1")
	output, err := cmd.Output()
	if err != nil || len(output) == 0 {
		return ""
	}

	ledDir := strings.TrimSpace(string(output))
	brightnessPath := filepath.Join(ledDir, "brightness")

	if _, err := os.Stat(brightnessPath); err == nil {
		return brightnessPath
	}
	return ""
}
