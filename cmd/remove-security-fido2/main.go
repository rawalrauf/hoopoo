// hoopoo:summary=Remove FIDO2 authentication from sudo and polkit.
// hoopoo:requires-sudo=true

package cmd_remove_security_fido2

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func removePAMConfig() error {
	// Remove from sudo
	sudoPAM := "/etc/pam.d/sudo"
	if content, err := os.ReadFile(sudoPAM); err == nil {
		if strings.Contains(string(content), "pam_u2f.so") {
			fmt.Println("Removing FIDO2 authentication from sudo...")
			cmd := exec.Command("sudo", "sed", "-i", "/pam_u2f\\.so/d", sudoPAM)
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("failed to update sudo PAM: %w", err)
			}
		}
	}

	// Remove from polkit
	polkitPAM := "/etc/pam.d/polkit-1"
	if content, err := os.ReadFile(polkitPAM); err == nil {
		if strings.Contains(string(content), "pam_u2f.so") {
			fmt.Println("Removing FIDO2 authentication from polkit...")
			cmd := exec.Command("sudo", "sed", "-i", "/pam_u2f\\.so/d", polkitPAM)
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("failed to update polkit PAM: %w", err)
			}
		}
	}

	return nil
}

func removeFIDO2Config() error {
	fido2Dir := "/etc/fido2"
	if _, err := os.Stat(fido2Dir); err == nil {
		fmt.Println("Removing FIDO2 configuration...")
		cmd := exec.Command("sudo", "rm", "-rf", fido2Dir)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to remove FIDO2 config: %w", err)
		}
	}
	return nil
}

func Run(argv []string) {
	fmt.Println("\033[32mRemoving FIDO2 device from authentication.\n\033[0m")

	// Remove PAM configuration
	if err := removePAMConfig(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// Remove FIDO2 config directory
	if err := removeFIDO2Config(); err != nil {
		fmt.Fprintf(os.Stderr, "warning: %v\n", err)
	}

	// Remove packages
	fmt.Println("Removing FIDO2 packages...")
	cmd := exec.Command("hoopoo", "pkg", "drop", "libfido2", "pam-u2f")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error removing packages: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\033[32mFIDO2 authentication has been completely removed.\033[0m")
}
