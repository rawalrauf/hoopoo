// hoopoo:summary=Toggle Waybar background transparency
// hoopoo:examples=hoopoo toggle waybar-transparency

package cmd_toggle_waybar_transparency

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hoopoo/pkg/system/paths"
	"hoopoo/pkg/toggle"
)

func Run(argv []string) {
	styleCSS := filepath.Join(paths.UserConfig(), "waybar", "style.css")
	transparentCSS := filepath.Join(paths.UserConfig(), "waybar", "transparent.css")

	if toggle.Enabled("waybar-transparent") {
		toggle.Clear("waybar-transparent")
		os.Remove(transparentCSS)

		content, err := os.ReadFile(styleCSS)
		if err == nil {
			lines := strings.Split(string(content), "\n")
			var filtered []string
			for _, line := range lines {
				if !strings.Contains(line, `@import "transparent.css"`) {
					filtered = append(filtered, line)
				}
			}
			os.WriteFile(styleCSS, []byte(strings.Join(filtered, "\n")), 0644)
		}

		exec.Command("hoopoo", "notification", "send", "󰍜  Waybar background restored", "-u", "low").Run()
	} else {
		toggle.Write("waybar-transparent", "")

		css := `window#waybar,
window#waybar * {
    background-color: transparent;
}
window#waybar {
    border-bottom: none;
}
`
		os.WriteFile(transparentCSS, []byte(css), 0644)

		content, err := os.ReadFile(styleCSS)
		if err == nil {
			lines := strings.Split(string(content), "\n")
			var modified []string
			for _, line := range lines {
				modified = append(modified, line)
				if strings.Contains(line, `@import`) && strings.Contains(line, `waybar.css`) {
					modified = append(modified, `@import "transparent.css";`)
				}
			}
			os.WriteFile(styleCSS, []byte(strings.Join(modified, "\n")), 0644)
		}

		exec.Command("hoopoo", "notification", "send", "󰍜  Waybar background transparent", "-u", "low").Run()
	}
}
