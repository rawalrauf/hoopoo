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

	"hoopoo/pkg/browser"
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
	currentBrowser, err := browser.GetDefault()
	if err != nil || currentBrowser != browserDesktop {
		return
	}

	// Try FindChromiumBased first (prefers Chromium and Chromium-based browsers)
	chromiumBased, err := browser.FindChromiumBased()
	if err == nil {
		// Try to find in SupportedBrowsers
		for key, info := range browser.SupportedBrowsers {
			if info.DesktopID == chromiumBased {
				browser.SetDefault(key)
				return
			}
		}
		// If not in SupportedBrowsers but exists, set directly
		exec.Command("xdg-settings", "set", "default-web-browser", chromiumBased).Run()
		exec.Command("xdg-mime", "default", chromiumBased, "x-scheme-handler/http").Run()
		exec.Command("xdg-mime", "default", chromiumBased, "x-scheme-handler/https").Run()
		exec.Command("xdg-mime", "default", chromiumBased, "text/html").Run()
		return
	}

	// Fallback to Firefox-based browsers (preference order)
	firefoxFallbacks := []string{"firefox", "librewolf", "floorp", "waterfox"}
	for _, fb := range firefoxFallbacks {
		if info, ok := browser.SupportedBrowsers[fb]; ok {
			locations := []string{
				filepath.Join(os.Getenv("HOME"), ".local/share/applications", info.DesktopID),
				filepath.Join(os.Getenv("HOME"), ".nix-profile/share/applications", info.DesktopID),
				filepath.Join("/usr/share/applications", info.DesktopID),
			}
			for _, path := range locations {
				if _, err := os.Stat(path); err == nil {
					browser.SetDefault(fb)
					return
				}
			}
		}
	}

	// No fallback available - leave unset
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo remove browser <chromium|chrome|brave|brave-origin|edge|firefox|zen>")
		os.Exit(1)
	}

	browserArg := os.Args[1]

	// Get browser info from pkg/browser
	browserInfo, ok := browser.SupportedBrowsers[browserArg]
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown browser: %s\n", browserArg)
		os.Exit(1)
	}

	// Confirm removal
	if !gumConfirm(fmt.Sprintf("Remove %s?", browserInfo.Name)) {
		os.Exit(0)
	}

	home := os.Getenv("HOME")

	switch browserArg {
	case "chromium":
		fmt.Println("Removing Chromium...")
		setFallbackDefaultBrowser(browserInfo.DesktopID)
		exec.Command("hoopoo", "pkg", "drop", "chromium").Run()

	case "chrome":
		fmt.Println("Removing Chrome...")
		setFallbackDefaultBrowser(browserInfo.DesktopID)
		exec.Command("hoopoo", "pkg", "drop", "google-chrome").Run()
		os.Remove(filepath.Join(home, ".config/chrome-flags.conf"))
		exec.Command("sudo", "rm", "-f", "/etc/opt/chrome/policies/managed/color.json").Run()

	case "edge":
		fmt.Println("Removing Edge...")
		setFallbackDefaultBrowser(browserInfo.DesktopID)
		exec.Command("hoopoo", "pkg", "drop", "microsoft-edge-stable-bin").Run()
		os.Remove(filepath.Join(home, ".config/microsoft-edge-stable-flags.conf"))
		exec.Command("sudo", "rm", "-f", "/etc/opt/edge/policies/managed/color.json").Run()

	case "brave":
		fmt.Println("Removing Brave...")
		setFallbackDefaultBrowser(browserInfo.DesktopID)
		exec.Command("hoopoo", "pkg", "drop", "brave-bin").Run()
		os.Remove(filepath.Join(home, ".config/brave-flags.conf"))

		// Only remove /etc/brave if brave-origin is not installed
		cmd := exec.Command("hoopoo", "pkg", "missing", "brave-origin-beta-bin")
		if cmd.Run() == nil {
			exec.Command("sudo", "rm", "-rf", "/etc/brave").Run()
		}

	case "brave-origin":
		fmt.Println("Removing Brave Origin...")
		setFallbackDefaultBrowser(browserInfo.DesktopID)
		exec.Command("hoopoo", "pkg", "drop", "brave-origin-beta-bin").Run()
		os.Remove(filepath.Join(home, ".config/brave-origin-beta-flags.conf"))

		// Only remove /etc/brave if brave is not installed
		cmd := exec.Command("hoopoo", "pkg", "missing", "brave-bin")
		if cmd.Run() == nil {
			exec.Command("sudo", "rm", "-rf", "/etc/brave").Run()
		}

	case "firefox":
		fmt.Println("Removing Firefox...")
		setFallbackDefaultBrowser(browserInfo.DesktopID)
		exec.Command("hoopoo", "pkg", "drop", "firefox").Run()

	case "zen":
		fmt.Println("Removing Zen...")
		setFallbackDefaultBrowser(browserInfo.DesktopID)
		exec.Command("hoopoo", "pkg", "drop", "zen-browser-bin").Run()

	default:
		fmt.Fprintf(os.Stderr, "Unknown browser: %s\n", browserArg)
		os.Exit(1)
	}

	fmt.Println("\nDone!")
}
