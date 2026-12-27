package cmd_remove_security_fingerprint

// hoopoo:summary=Remove fingerprint authentication from sudo, polkit, and lock screen.
// hoopoo:requires-sudo=true

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hoopoo/pkg/system/paths"
)

func removePAMConfig() error {
	// Remove from sudo
	sudoPAM := "/etc/pam.d/sudo"
	if content, err := os.ReadFile(sudoPAM); err == nil {
		if strings.Contains(string(content), "pam_fprintd.so") {
			fmt.Println("Removing fingerprint authentication from sudo...")
			cmd := exec.Command("sudo", "sed", "-i", "/pam_fprintd\\.so/d", sudoPAM)
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("failed to update sudo PAM: %w", err)
			}
		}
	}

	// Remove from polkit
	polkitPAM := "/etc/pam.d/polkit-1"
	if content, err := os.ReadFile(polkitPAM); err == nil {
		if strings.Contains(string(content), "pam_fprintd.so") {
			fmt.Println("Removing fingerprint authentication from polkit...")
			cmd := exec.Command("sudo", "sed", "-i", "/pam_fprintd\\.so/d", polkitPAM)
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("failed to update polkit PAM: %w", err)
			}
		}
	}

	return nil
}

func removeHyprlockFingerprint() error {
	hyprlockConf := filepath.Join(paths.UserConfig(), "hypr", "hyprlock.conf")

	// Read the config
	content, err := os.ReadFile(hyprlockConf)
	if err != nil {
		return fmt.Errorf("failed to read hyprlock config: %w", err)
	}

	modified := string(content)
	changed := false

	// Remove fingerprint icon from placeholder
	if strings.Contains(modified, "placeholder_text =") {
		fmt.Println("Removing fingerprint icon from hyprlock placeholder text...")
		lines := strings.Split(modified, "\n")
		for i, line := range lines {
			if strings.Contains(line, "placeholder_text =") {
				lines[i] = "    placeholder_text = Enter Password"
				changed = true
				break
			}
		}
		modified = strings.Join(lines, "\n")
	}

	// Disable fingerprint
	if strings.Contains(modified, "fingerprint:enabled =") {
		lines := strings.Split(modified, "\n")
		for i, line := range lines {
			if strings.Contains(line, "fingerprint:enabled =") {
				lines[i] = "  fingerprint:enabled = false"
				changed = true
				break
			}
		}
		modified = strings.Join(lines, "\n")
	}

	if changed {
		if err := os.WriteFile(hyprlockConf, []byte(modified), 0644); err != nil {
			return fmt.Errorf("failed to write hyprlock config: %w", err)
		}
	}

	return nil
}

func Run(argv []string) {
	fmt.Println("\033[32mRemoving fingerprint scanner from authentication.\n\033[0m")

	// Remove PAM configuration
	if err := removePAMConfig(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// Remove hyprlock fingerprint icon
	if err := removeHyprlockFingerprint(); err != nil {
		fmt.Fprintf(os.Stderr, "warning: %v\n", err)
	}

	// Remove packages
	fmt.Println("Removing fingerprint packages...")
	cmd := exec.Command("hoopoo", "pkg", "drop", "fprintd", "libfprint-git")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error removing packages: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\033[32mFingerprint authentication has been completely removed.\033[0m")
}
