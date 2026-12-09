// hoopoo:summary=Remove a supported browser and clean up Hoopoo browser defaults.
// hoopoo:args=<chromium|chrome|brave|brave-origin|edge|firefox|zen>
// hoopoo:examples=hoopoo remove browser firefox | hoopoo remove browser brave
// hoopoo:group=remove
// hoopoo:name=browser
// hoopoo:requires-sudo=true

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func gumConfirm(message string) bool {
	cmd := exec.Command("gum", "confirm", message)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run() == nil
}

func setFallbackDefaultBrowser(browserDesktop string) {
	// Get current default browser
	cmd := exec.Command("xdg-settings", "get", "default-web-browser")
	output, err := cmd.Output()
	if err != nil {
		return
	}

	currentBrowser := string(output)
	if currentBrowser != browserDesktop+"\n" {
		return
	}

	// Check if chromium is available as fallback
	if exec.Command("which", "chromium").Run() == nil {
		exec.Command("xdg-settings", "set", "default-web-browser", "chromium.desktop").Run()
		exec.Command("xdg-mime", "default", "chromium.desktop", "x-scheme-handler/http").Run()
		exec.Command("xdg-mime", "default", "chromium.desktop", "x-scheme-handler/https").Run()
		exec.Command("xdg-mime", "default", "chromium.desktop", "text/html").Run()
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo remove browser <chromium|chrome|brave|brave-origin|edge|firefox|zen>")
		os.Exit(1)
	}

	browser := os.Args[1]

	// Display names for confirmation
	displayNames := map[string]string{
		"chromium":      "Chromium",
		"chrome":        "Google Chrome",
		"edge":          "Microsoft Edge",
		"brave":         "Brave",
		"brave-origin":  "Brave Origin",
		"firefox":       "Firefox",
		"zen":           "Zen Browser",
	}

	displayName := displayNames[browser]
	if displayName == "" {
		displayName = browser
	}

	// Confirm removal
	if !gumConfirm(fmt.Sprintf("Remove %s?", displayName)) {
		os.Exit(0)
	}

	home := os.Getenv("HOME")

	switch browser {
	case "chromium":
		fmt.Println("Removing Chromium...")
		setFallbackDefaultBrowser("chromium.desktop")
		exec.Command("hoopoo", "pkg", "drop", "chromium").Run()

	case "chrome":
		fmt.Println("Removing Chrome...")
		setFallbackDefaultBrowser("google-chrome.desktop")
		exec.Command("hoopoo", "pkg", "drop", "google-chrome").Run()
		os.Remove(filepath.Join(home, ".config/chrome-flags.conf"))
		exec.Command("sudo", "rm", "-f", "/etc/opt/chrome/policies/managed/color.json").Run()

	case "edge":
		fmt.Println("Removing Edge...")
		setFallbackDefaultBrowser("microsoft-edge.desktop")
		exec.Command("hoopoo", "pkg", "drop", "microsoft-edge-stable-bin").Run()
		os.Remove(filepath.Join(home, ".config/microsoft-edge-stable-flags.conf"))
		exec.Command("sudo", "rm", "-f", "/etc/opt/edge/policies/managed/color.json").Run()

	case "brave":
		fmt.Println("Removing Brave...")
		setFallbackDefaultBrowser("brave-browser.desktop")
		exec.Command("hoopoo", "pkg", "drop", "brave-bin").Run()
		os.Remove(filepath.Join(home, ".config/brave-flags.conf"))

		// Only remove /etc/brave if brave-origin is not installed
		cmd := exec.Command("hoopoo", "pkg", "missing", "brave-origin-beta-bin")
		if cmd.Run() == nil {
			exec.Command("sudo", "rm", "-rf", "/etc/brave").Run()
		}

	case "brave-origin":
		fmt.Println("Removing Brave Origin...")
		setFallbackDefaultBrowser("brave-origin-beta.desktop")
		exec.Command("hoopoo", "pkg", "drop", "brave-origin-beta-bin").Run()
		os.Remove(filepath.Join(home, ".config/brave-origin-beta-flags.conf"))

		// Only remove /etc/brave if brave is not installed
		cmd := exec.Command("hoopoo", "pkg", "missing", "brave-bin")
		if cmd.Run() == nil {
			exec.Command("sudo", "rm", "-rf", "/etc/brave").Run()
		}

	case "firefox":
		fmt.Println("Removing Firefox...")
		setFallbackDefaultBrowser("firefox.desktop")
		exec.Command("hoopoo", "pkg", "drop", "firefox").Run()

	case "zen":
		fmt.Println("Removing Zen...")
		setFallbackDefaultBrowser("zen.desktop")
		exec.Command("hoopoo", "pkg", "drop", "zen-browser-bin").Run()

	default:
		fmt.Fprintf(os.Stderr, "Unknown browser: %s\n", browser)
		os.Exit(1)
	}

	fmt.Println("\nDone!")
}
