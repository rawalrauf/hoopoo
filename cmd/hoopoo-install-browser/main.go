package main

// hoopoo:summary=Install a supported browser.
// hoopoo:args=<chrome|brave|brave-origin|edge|firefox|zen>
// hoopoo:examples=hoopoo install browser firefox | hoopoo install browser brave

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"hoopoo/pkg/browser"
	"hoopoo/pkg/system/paths"
)

func gumConfirm(message string) bool {
	cmd := exec.Command("gum", "confirm", message)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run() == nil
}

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

func setupChromiumBrowser(browserName string) {
	homeDir := os.Getenv("HOME")

	// Map browser to policy directory and flags file
	var policyDir, flagsFile string

	switch browserName {
	case "chrome":
		policyDir = "/etc/opt/chrome/policies/managed"
		flagsFile = filepath.Join(homeDir, ".config", "chrome-flags.conf")
	case "edge":
		policyDir = "/etc/opt/edge/policies/managed"
		flagsFile = filepath.Join(homeDir, ".config", "microsoft-edge-stable-flags.conf")
	case "brave":
		policyDir = "/etc/brave/policies/managed"
		flagsFile = filepath.Join(homeDir, ".config", "brave-flags.conf")
	case "brave-origin":
		policyDir = "/etc/brave/policies/managed"
		flagsFile = filepath.Join(homeDir, ".config", "brave-origin-beta-flags.conf")
	}

	// Setup policy directory
	setupPolicyDirectory(policyDir)

	// Copy chromium flags (includes extensions)
	if browserName == "brave-origin" {
		// FIXME: Use normal chromium flags when Brave Origin wrapper has been fixed
		os.MkdirAll(filepath.Dir(flagsFile), 0755)
		hoopooPath := paths.Hoopoo()
		flagsContent := fmt.Sprintf("--load-extension=%s/default/chromium/extensions/copy-url\n", hoopooPath)
		os.WriteFile(flagsFile, []byte(flagsContent), 0644)
	} else {
		copyChromiumFlags(flagsFile)
	}

	// Apply theme
	exec.Command("hoopoo", "theme", "set", "browser").Run()
}

func setupFirefoxBrowser(browserName string) {
	var distributionDir string

	switch browserName {
	case "firefox":
		distributionDir = "/usr/lib/firefox/distribution"
	case "zen":
		distributionDir = "/opt/zen-browser/distribution"
	}

	setupFirefoxPreferences(distributionDir)
	setupFirefoxWayland()
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo install browser <chrome|brave|brave-origin|edge|firefox|zen>")
		os.Exit(1)
	}

	browserName := os.Args[1]

	// Validate browser
	browserInfo, ok := browser.SupportedBrowsers[browserName]
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown browser: %s\n", browserName)
		os.Exit(1)
	}

	// Confirm installation
	if !gumConfirm(fmt.Sprintf("Install %s?", browserInfo.Name)) {
		os.Exit(0)
	}

	// Determine package name and installation flow
	var packageName string
	var isChromium bool

	switch browserName {
	case "chrome":
		packageName = "google-chrome"
		isChromium = true
	case "edge":
		packageName = "microsoft-edge-stable-bin"
		isChromium = true
	case "brave":
		packageName = "brave-bin"
		isChromium = true
	case "brave-origin":
		packageName = "brave-origin-beta-bin"
		isChromium = true
	case "firefox":
		packageName = "firefox"
		isChromium = false
	case "zen":
		packageName = "zen-browser-bin"
		isChromium = false
	default:
		fmt.Fprintf(os.Stderr, "Unknown browser: %s\n", browserName)
		os.Exit(1)
	}

	fmt.Printf("Installing %s...\n", browserInfo.Name)

	// Install package
	cmd := exec.Command("hoopoo", "pkg", "add", packageName)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}

	// Browser-specific setup
	if isChromium {
		setupChromiumBrowser(browserName)
	} else {
		setupFirefoxBrowser(browserName)
	}

	announceBrowserInstalled(browserInfo.Name)
}
