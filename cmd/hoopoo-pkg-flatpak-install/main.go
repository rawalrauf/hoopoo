// hoopoo:summary=Install Flatpak applications from Flathub.
// hoopoo:group=pkg
// hoopoo:name=flatpak install

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	// Get list of Flatpak apps
	listCmd := exec.Command("flatpak", "remote-ls", "flathub", "--app", "--columns=name,application")

	fzfCmd := exec.Command("fzf",
		"--multi",
		"--delimiter=\t",
		"--with-nth=1",
		"--preview", "hoopoo-pkg-flatpak-preview {}",
		"--preview-label", "alt-p: toggle, alt-j/k: scroll, tab: select",
		"--preview-label-pos", "bottom",
		"--preview-window", "down:65%:wrap",
		"--bind", "alt-p:toggle-preview",
		"--bind", "alt-d:preview-half-page-down,alt-u:preview-half-page-up",
		"--bind", "alt-k:preview-up,alt-j:preview-down",
		"--color", "pointer:green,marker:green",
	)

	// Pipe flatpak output directly to fzf
	fzfCmd.Stdin, _ = listCmd.StdoutPipe()
	fzfCmd.Stderr = os.Stderr

	// Start flatpak list first
	if err := listCmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to list flatpak apps: %v\n", err)
		os.Exit(1)
	}

	// Get fzf output
	selections, err := fzfCmd.Output()
	if err != nil {
		os.Exit(0) // User cancelled
	}

	selectionStr := strings.TrimSpace(string(selections))
	if selectionStr == "" {
		os.Exit(0)
	}

	// Install selected apps
	lines := strings.Split(selectionStr, "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}

		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			continue
		}

		appName := parts[0]
		appID := parts[1]

		fmt.Printf("\nInstalling: %s\n\n", appName)

		// Install with flatpak (let flatpak handle all output naturally)
		install := exec.Command("flatpak", "install", "flathub", appID, "-y")
		install.Stdout = os.Stdout
		install.Stderr = os.Stderr
		install.Stdin = os.Stdin

		if err := install.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "error: failed to install %s: %v\n", appName, err)
		}
	}
}
