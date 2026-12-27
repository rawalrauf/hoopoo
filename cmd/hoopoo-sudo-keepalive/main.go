package cmd_sudo_keepalive

// hoopoo:summary=Prompt for sudo once and keep the credential alive in the background.
// hoopoo:requires-sudo=true

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

func Run(argv []string) {
	// Initial sudo prompt
	cmd := exec.Command("sudo", "-v")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to authorize sudo: %v\n", err)
		os.Exit(1)
	}

	// Start background keepalive goroutine
	done := make(chan bool)
	go keepaliveSudo(done)

	// Wait for signals (Ctrl+C, kill, etc.)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	// Block until signal received
	<-sigChan

	// Stop keepalive goroutine
	close(done)
}

func keepaliveSudo(done chan bool) {
	parentPID := os.Getppid() // Remember initial parent PID
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			// Check if parent process still exists (orphan detection)
			if os.Getppid() != parentPID {
				// Parent died (PPID changed to 1 = init/systemd), exit cleanly
				return
			}
			// Refresh sudo timestamp (non-interactive)
			cmd := exec.Command("sudo", "-n", "true")
			cmd.Run() // ignore errors
		}
	}
}
