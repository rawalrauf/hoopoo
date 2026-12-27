// hoopoo:summary=Create or restore system snapshots with snapper.
// hoopoo:args=<create|restore>
// hoopoo:requires-sudo=true

package cmd_snapshot

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo snapshot <create|restore>")
		os.Exit(1)
	}

	command := argv[0]

	// Check if snapper is installed
	if _, err := exec.LookPath("snapper"); err != nil {
		os.Exit(127) // hoopoo update can ignore if snapper not available
	}

	switch command {
	case "create":
		createSnapshot()
	case "restore":
		restoreSnapshot()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		os.Exit(1)
	}
}

func createSnapshot() {
	// Get version for description
	out, err := exec.Command("hoopoo", "version").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to get version")
		os.Exit(1)
	}
	version := strings.TrimSpace(string(out))

	fmt.Println("\033[32mCreate system snapshot\033[0m")

	// Get snapper configs
	cmd := exec.Command("sudo", "snapper", "--csvout", "list-configs")
	var outBuf bytes.Buffer
	cmd.Stdout = &outBuf
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Failed to list snapper configs")
		os.Exit(1)
	}

	// Parse CSV output (skip header line)
	lines := strings.Split(outBuf.String(), "\n")
	var configs []string
	for i, line := range lines {
		if i == 0 || line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) > 0 {
			configs = append(configs, parts[0])
		}
	}

	// Create snapshot for each config
	for _, config := range configs {
		exec.Command("sudo", "snapper", "-c", config, "create", "-c", "number", "-d", version).Run()
		exec.Command("sudo", "snapper", "-c", config, "cleanup", "number").Run()
	}
	fmt.Println()
}

func restoreSnapshot() {
	cmd := exec.Command("sudo", "limine-snapper-restore")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Run()
}
