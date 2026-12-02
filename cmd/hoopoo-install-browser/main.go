package main

// hoopoo:summary=Install a supported browser.
// hoopoo:args=<chrome|brave|brave-origin|edge|firefox|zen>
// hoopoo:examples=hoopoo install browser firefox | hoopoo install browser brave

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"hoopoo/pkg/system/paths"
)

func setupPolicyDirectory(dir string) error {
	cmd := exec.Command("sudo", "mkdir", "-p", dir)
	cmd.Run()
	cmd = exec.Command("sudo", "chmod", "a+rw", dir)
	return cmd.Run()
}

func announceBrowserInstalled(name string) {
	fmt.Printf("\n%s browser installed. Make it the default via Setup > Defaults > Browser.\n", name)
}

func copyChromiumFlags(destPath string) error {
	hoopooPath := paths.Hoopoo()

	os.MkdirAll(filepath.Dir(destPath), 0755)

	srcFlags := filepath.Join(hoopooPath, "config", "chromium-flags.conf")
	cmd := exec.Command("cp", "-f", srcFlags, destPath)
	cmd.Run()

	// Install yt-dlp extension
	cmd = exec.Command("hoopoo", "install", "chromium", "ytdlp")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()

	return nil
}

func setupFirefoxPreferences(distributionDir string) error {
	hoopooPath := paths.Hoopoo()

	if err := setupPolicyDirectory(distributionDir); err != nil {
		return err
	}

	policiesJSON := filepath.Join(hoopooPath, "default", "firefox", "policies.json")
	destPolicies := filepath.Join(distributionDir, "policies.json")
	cmd := exec.Command("sudo", "cp", "-f", policiesJSON, destPolicies)
	return cmd.Run()
}

func setupFirefoxWayland() error {
	homeDir := os.Getenv("HOME")
	envDir := filepath.Join(homeDir, ".config", "environment.d")
	os.MkdirAll(envDir, 0755)

	envFile := filepath.Join(envDir, "hoopoo-firefox-wayland.conf")
	return os.WriteFile(envFile, []byte("MOZ_ENABLE_WAYLAND=1\n"), 0644)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo install browser <chrome|brave|brave-origin|edge|firefox|zen>")
		os.Exit(1)
	}

	browser := os.Args[1]
	homeDir := os.Getenv("HOME")

	switch browser {
	case "chrome":
		fmt.Println("Installing Chrome...")
		cmd := exec.Command("hoopoo", "pkg", "add", "google-chrome")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			os.Exit(1)
		}

		setupPolicyDirectory("/etc/opt/chrome/policies/managed")
		copyChromiumFlags(filepath.Join(homeDir, ".config", "chrome-flags.conf"))
		exec.Command("hoopoo", "theme", "set", "browser").Run()
		announceBrowserInstalled("Chrome")

	case "edge":
		fmt.Println("Installing Edge...")
		cmd := exec.Command("hoopoo", "pkg", "add", "microsoft-edge-stable-bin")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			os.Exit(1)
		}

		setupPolicyDirectory("/etc/opt/edge/policies/managed")
		copyChromiumFlags(filepath.Join(homeDir, ".config", "microsoft-edge-stable-flags.conf"))
		exec.Command("hoopoo", "theme", "set", "browser").Run()
		announceBrowserInstalled("Edge")

	case "brave":
		fmt.Println("Installing Brave...")
		cmd := exec.Command("hoopoo", "pkg", "add", "brave-bin")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			os.Exit(1)
		}

		setupPolicyDirectory("/etc/brave/policies/managed")
		copyChromiumFlags(filepath.Join(homeDir, ".config", "brave-flags.conf"))
		exec.Command("hoopoo", "theme", "set", "browser").Run()
		announceBrowserInstalled("Brave")

	case "brave-origin":
		fmt.Println("Installing Brave Origin...")
		cmd := exec.Command("hoopoo", "pkg", "add", "brave-origin-beta-bin")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			os.Exit(1)
		}

		setupPolicyDirectory("/etc/brave/policies/managed")
		os.MkdirAll(filepath.Join(homeDir, ".config"), 0755)

		// FIXME: Use normal chromium flags when Brave Origin wrapper has been fixed
		hoopooPath := paths.Hoopoo()
		flagsContent := fmt.Sprintf("--load-extension=%s/default/chromium/extensions/copy-url\n",
			hoopooPath)
		os.WriteFile(filepath.Join(homeDir, ".config", "brave-origin-beta-flags.conf"),
			[]byte(flagsContent), 0644)

		exec.Command("hoopoo", "theme", "set", "browser").Run()
		announceBrowserInstalled("Brave Origin")

	case "firefox":
		fmt.Println("Installing Firefox...")
		cmd := exec.Command("hoopoo", "pkg", "add", "firefox")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			os.Exit(1)
		}

		setupFirefoxPreferences("/usr/lib/firefox/distribution")
		setupFirefoxWayland()
		announceBrowserInstalled("Firefox")

	case "zen":
		fmt.Println("Installing Zen...")
		cmd := exec.Command("hoopoo", "pkg", "add", "zen-browser-bin")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			os.Exit(1)
		}

		setupFirefoxPreferences("/opt/zen-browser/distribution")
		setupFirefoxWayland()
		announceBrowserInstalled("Zen")

	default:
		fmt.Fprintf(os.Stderr, "Unknown browser: %s\n", browser)
		os.Exit(1)
	}
}
