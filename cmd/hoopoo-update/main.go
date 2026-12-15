package main

// hoopoo:summary=Update Hoopoo and system packages.
// hoopoo:args=[-y]
// hoopoo:examples=hoopoo update | hoopoo update -y
// hoopoo:requires-sudo=true

import (
	"fmt"
	"os"
	"os/exec"
)

const (
	updateLog        = "/tmp/hoopoo-update.log"
	loggedEnvVar     = "HOOPOO_UPDATE_LOGGED"
	supportURL       = "https://github.com/rawalrauf/hoopoo/discussions/categories/general"
)

func main() {
	// If not already logging, re-exec with script command for session logging
	if os.Getenv(loggedEnvVar) == "" {
		reexecWithLogging()
		return
	}

	// Set up error trap (bash equivalent: trap 'echo ...' ERR)
	// In Go, we handle errors explicitly at each step

	// Check for -y flag (skip confirmation)
	skipConfirm := len(os.Args) > 1 && os.Args[1] == "-y"

	// Confirm update (unless -y)
	if !skipConfirm {
		confirmCmd := exec.Command("hoopoo", "update", "confirm")
		confirmCmd.Stdin = os.Stdin
		confirmCmd.Stdout = os.Stdout
		confirmCmd.Stderr = os.Stderr
		if err := confirmCmd.Run(); err != nil {
			os.Exit(1) // user cancelled
		}
	}

	// Prompt for sudo password once (before starting background keepalive)
	sudoAuthCmd := exec.Command("sudo", "-v")
	sudoAuthCmd.Stdin = os.Stdin
	sudoAuthCmd.Stdout = os.Stdout
	sudoAuthCmd.Stderr = os.Stderr
	if err := sudoAuthCmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: sudo authentication failed: %v\n", err)
		os.Exit(1)
	}

	// Start sudo keepalive in background (refresh every 60s, no more prompts)
	sudoCmd := exec.Command("hoopoo", "sudo", "keepalive")
	if err := sudoCmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to start sudo keepalive: %v\n", err)
	}
	defer func() {
		if sudoCmd.Process != nil {
			sudoCmd.Process.Kill()
		}
	}()

	// Create snapshot (optional, ignore if snapper not installed)
	cmd := exec.Command("hoopoo", "snapshot", "create")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 127 {
			// Exit code 127 = snapper not installed, continue
		} else {
			showErrorMessage()
			os.Exit(1)
		}
	}

	// Pull latest Hoopoo changes
	if err := runStep("hoopoo", "update", "git"); err != nil {
		showErrorMessage()
		os.Exit(1)
	}

	// Run the full update pipeline
	if err := runStep("hoopoo", "update", "perform"); err != nil {
		showErrorMessage()
		os.Exit(1)
	}
}

func reexecWithLogging() {
	// Build script command with current binary and args
	args := append([]string{"-qefc", os.Args[0]}, os.Args[1:]...)

	cmd := exec.Command("script", append(args, updateLog)...)
	cmd.Env = append(os.Environ(), loggedEnvVar+"=1")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		os.Exit(1)
	}
	os.Exit(0)
}

func runStep(command ...string) error {
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func showErrorMessage() {
	fmt.Println()
	fmt.Println("\033[0;31mSomething went wrong during the update!")
	fmt.Println()
	fmt.Println("Please review the output above carefully, correct the error, and retry the update.")
	fmt.Println()
	fmt.Printf("If you need assistance, get help from the community at %s\033[0m\n", supportURL)
}
