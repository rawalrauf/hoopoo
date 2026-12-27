// hoopoo:summary=Open the Docker TUI (lazydocker) with access to the Docker daemon.
// hoopoo:group=launch
// hoopoo:name=docker-tui
// hoopoo:hidden=true

package cmd_launch_docker_tui

import (
	"fmt"
	"os"
	"os/exec"
)

func Run(argv []string) {
	// Check if lazydocker is installed
	if _, err := exec.LookPath("lazydocker"); err != nil {
		fmt.Fprintln(os.Stderr, "lazydocker is not installed")
		fmt.Fprintln(os.Stderr, "Install with: sudo pacman -S lazydocker")
		os.Exit(1)
	}

	// Check if Docker needs sudo (using hoopoo sudo docker helper)
	needsSudo := exec.Command("hoopoo", "sudo", "docker").Run() == nil

	if needsSudo {
		// Use pkexec to run lazydocker with elevated privileges
		// Preserve TERM for TUI rendering
		term := os.Getenv("TERM")
		if term == "" {
			term = "xterm-256color"
		}

		cmd := exec.Command("pkexec", "/usr/bin/env", "TERM="+term, "lazydocker")
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		
		if err := cmd.Run(); err != nil {
			os.Exit(1)
		}
	} else {
		// User has direct Docker access (in docker group)
		cmd := exec.Command("lazydocker")
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		
		if err := cmd.Run(); err != nil {
			os.Exit(1)
		}
	}
}
