// hoopoo:summary=Apply the current theme keyboard color to Framework Laptop 16 keyboards.
// hoopoo:args=
// hoopoo:examples=hoopoo theme set keyboard f16
// hoopoo:hidden=true

package cmd_theme_set_keyboard_f16

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	if _, err := exec.LookPath("qmk_hid"); err != nil {
		return
	}

	themePath := filepath.Join(paths.UserConfig(), "hoopoo/current/theme/keyboard.rgb")
	content, err := os.ReadFile(themePath)
	if err != nil {
		return
	}

	hex := strings.TrimSpace(string(content))
	hex = strings.TrimPrefix(hex, "#")

	if len(hex) != 6 {
		return
	}

	r, _ := strconv.ParseInt(hex[0:2], 16, 64)
	g, _ := strconv.ParseInt(hex[2:4], 16, 64)
	b, _ := strconv.ParseInt(hex[4:6], 16, 64)

	h, s := rgbToHS(float64(r)/255.0, float64(g)/255.0, float64(b)/255.0)

	exec.Command("qmk_hid", "via", "--rgb-effect", "1").Run()
	exec.Command("qmk_hid", "via", "--rgb-hue", fmt.Sprintf("%d", h)).Run()
	exec.Command("qmk_hid", "via", "--rgb-saturation", fmt.Sprintf("%d", s)).Run()
	exec.Command("qmk_hid", "via", "--rgb-brightness", "100").Run()
	exec.Command("qmk_hid", "via", "--save").Run()
}

func rgbToHS(r, g, b float64) (int, int) {
	max := r
	if g > max {
		max = g
	}
	if b > max {
		max = b
	}

	min := r
	if g < min {
		min = g
	}
	if b < min {
		min = b
	}

	diff := max - min

	var h, s float64

	if diff == 0 {
		h = 0
	} else if max == r {
		h = 60 * (((g - b) / diff) + 0)
		if h < 0 {
			h += 360
		}
	} else if max == g {
		h = 60 * (((b - r) / diff) + 2)
	} else {
		h = 60 * (((r - g) / diff) + 4)
	}

	if max == 0 {
		s = 0
	} else {
		s = diff / max
	}

	return int(h * 255 / 360), int(s * 255)
}
