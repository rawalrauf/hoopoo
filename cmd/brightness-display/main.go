// hoopoo:summary=Adjust brightness on the most likely display device.
// hoopoo:args=<+N%|N%-|N%|off|on>
// hoopoo:examples=hoopoo brightness display +5% | hoopoo brightness display 5%- | hoopoo brightness display 50% | hoopoo brightness display off | hoopoo brightness display on

package cmd_brightness_display

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func detectBacklightDevice() string {
	backlightDir := "/sys/class/backlight"

	entries, err := os.ReadDir(backlightDir)
	if err != nil || len(entries) == 0 {
		return ""
	}

	priorities := []string{"amdgpu_bl*", "intel_backlight", "acpi_video*"}

	for _, pattern := range priorities {
		for _, entry := range entries {
			name := entry.Name()
			matched, _ := filepath.Match(pattern, name)
			if matched {
				return name
			}
		}
	}

	return entries[0].Name()
}

func getCurrentBrightness(device string) int {
	cmd := exec.Command("brightnessctl", "-d", device, "-m")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	parts := strings.Split(strings.TrimSpace(string(output)), ",")
	if len(parts) >= 4 {
		percentStr := strings.TrimSuffix(parts[3], "%")
		percent, _ := strconv.Atoi(percentStr)
		return percent
	}

	return 0
}

func setBrightness(device, value string) {
	exec.Command("brightnessctl", "-d", device, "set", value).Run()
}

func showOSD(device string) {
	current := getCurrentBrightness(device)
	exec.Command("hoopoo", "swayosd", "brightness", strconv.Itoa(current)).Run()
}

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		argv = append(argv, "+5%")
	}

	step := argv[0]

	if step == "off" {
		exec.Command("niri", "msg", "action", "power-off-monitors").Run()
		return
	}

	if step == "on" {
		exec.Command("niri", "msg", "action", "power-on-monitors").Run()
		return
	}

	device := detectBacklightDevice()
	if device == "" {
		fmt.Fprintln(os.Stderr, "error: no backlight device found")
		os.Exit(1)
	}

	current := getCurrentBrightness(device)

	if step == "+5%" {
		var target int
		if current < 5 {
			target = current + 1
		} else {
			target = current + 5
		}
		if target > 100 {
			target = 100
		}
		step = fmt.Sprintf("%d%%", target)
	} else if step == "5%-" {
		var target int
		if current <= 5 {
			target = current - 1
		} else {
			target = current - 5
		}
		if target < 1 {
			target = 1
		}
		step = fmt.Sprintf("%d%%", target)
	}

	setBrightness(device, step)
	showOSD(device)
}
