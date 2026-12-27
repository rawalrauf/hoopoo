// hoopoo:summary=Apply the current theme color to Chromium, Chrome, Edge, and Brave.
// hoopoo:args=
// hoopoo:examples=hoopoo theme set browser
// hoopoo:hidden=true

package cmd_theme_set_browser

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"hoopoo/pkg/system/paths"
	"hoopoo/pkg/system/process"
)

func Run(argv []string) {
	chromiumTheme := filepath.Join(paths.UserConfig(), "hoopoo/current/theme/chromium.theme")
	
	var themeHex string
	if content, err := os.ReadFile(chromiumTheme); err == nil {
		rgb := strings.TrimSpace(string(content))
		parts := strings.Split(rgb, ",")
		if len(parts) == 3 {
			r, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
			g, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
			b, _ := strconv.Atoi(strings.TrimSpace(parts[2]))
			themeHex = fmt.Sprintf("#%02x%02x%02x", r, g, b)
		}
	}
	
	if themeHex == "" {
		themeHex = "#1c2027"
	}

	setBrowserPolicy("/etc/chromium/policies/managed", themeHex)
	refreshBrowser("chromium", "chromium", "-x")

	setBrowserPolicy("/etc/opt/chrome/policies/managed", themeHex)
	refreshBrowser("chrome", "google-chrome-stable", "-x")
	if !refreshBrowser("chrome", "google-chrome-stable", "-x") {
		refreshBrowser("chrome", "google-chrome", "-x")
	}

	setBrowserPolicy("/etc/opt/edge/policies/managed", themeHex)
	refreshBrowser("msedge", "microsoft-edge-stable", "-x")

	setBrowserPolicy("/etc/brave/policies/managed", themeHex)
	refreshBrowser("brave", "brave", "-x")
	refreshBrowser("brave-origin-beta", "brave-origin-beta", "-f")
}

func setBrowserPolicy(policyDir, themeHex string) {
	if _, err := os.Stat(policyDir); os.IsNotExist(err) {
		return
	}

	policyFile := filepath.Join(policyDir, "color.json")
	content := fmt.Sprintf(`{"BrowserThemeColor": "%s", "BrowserColorScheme": "device"}`, themeHex)
	os.WriteFile(policyFile, []byte(content), 0644)
}

func refreshBrowser(processName, command, pgrepFlag string) bool {
	if _, err := exec.LookPath(command); err != nil {
		return false
	}

	var running bool
	if pgrepFlag == "-x" {
		running = process.IsRunning(processName)
	} else {
		running = process.IsRunningByPattern(processName)
	}

	if !running {
		return false
	}

	exec.Command(command, "--refresh-platform-policy", "--no-startup-window").Run()
	return true
}
