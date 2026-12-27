// hoopoo:summary=Set up fingerprint authentication for sudo, polkit, and lock screen.
// hoopoo:requires-sudo=true

package cmd_setup_security_fingerprint

import (
  "fmt"
  "os"
  "os/exec"
  "strings"
)

const (
  colorRed   = "\033[31m"
  colorGreen = "\033[32m"
  colorReset = "\033[0m"
)

func checkFingerprintHardware() error {
  cmd := exec.Command("fprintd-list", os.Getenv("USER"))
  output, err := cmd.CombinedOutput()
  
  if err != nil || len(strings.TrimSpace(string(output))) == 0 {
    fmt.Printf("%s\nNo fingerprint sensor detected.%s\n", colorRed, colorReset)
    return fmt.Errorf("no fingerprint sensor found")
  }
  
  return nil
}

func setupPAMConfig() error {
  // Configure sudo
  checkCmd := exec.Command("grep", "-q", "pam_fprintd.so", "/etc/pam.d/sudo")
  if err := checkCmd.Run(); err != nil {
    fmt.Println("Configuring sudo for fingerprint authentication...")
    sedCmd := exec.Command("sudo", "sed", "-i", "1i auth    sufficient pam_fprintd.so", "/etc/pam.d/sudo")
    sedCmd.Stdout = os.Stdout
    sedCmd.Stderr = os.Stderr
    if err := sedCmd.Run(); err != nil {
      return fmt.Errorf("failed to configure sudo: %w", err)
    }
  }

  // Check if polkit-1 exists
  if _, err := os.Stat("/etc/pam.d/polkit-1"); err == nil {
    // File exists, check if already configured
    checkCmd := exec.Command("grep", "-q", "pam_fprintd.so", "/etc/pam.d/polkit-1")
    if err := checkCmd.Run(); err != nil {
      fmt.Println("Configuring polkit for fingerprint authentication...")
      sedCmd := exec.Command("sudo", "sed", "-i", "1i auth      sufficient pam_fprintd.so", "/etc/pam.d/polkit-1")
      sedCmd.Stdout = os.Stdout
      sedCmd.Stderr = os.Stderr
      if err := sedCmd.Run(); err != nil {
        return fmt.Errorf("failed to configure polkit: %w", err)
      }
    }
  } else {
    // File doesn't exist, create it
    fmt.Println("Creating polkit configuration with fingerprint authentication...")
    polkitConfig := `auth      sufficient pam_fprintd.so
auth      required pam_unix.so

account   required pam_unix.so
password  required pam_unix.so
session   required pam_unix.so
`
    teeCmd := exec.Command("sudo", "tee", "/etc/pam.d/polkit-1")
    teeCmd.Stdin = strings.NewReader(polkitConfig)
    teeCmd.Stdout = nil
    teeCmd.Stderr = os.Stderr
    if err := teeCmd.Run(); err != nil {
      return fmt.Errorf("failed to create polkit config: %w", err)
    }
  }

  return nil
}

func addHyprlockFingerprintIcon() error {
  hyprlockConf := os.ExpandEnv("$HOME/.config/hypr/hyprlock.conf")
  
  // Update placeholder text
  fmt.Println("Adding fingerprint icon to hyprlock placeholder text...")
  sedCmd := exec.Command("sed", "-i", "s/placeholder_text = .*/placeholder_text = <span> Enter Password 󰈷 <\\/span>/", hyprlockConf)
  if err := sedCmd.Run(); err != nil {
    return fmt.Errorf("failed to update placeholder text: %w", err)
  }

  // Enable fingerprint
  sedCmd = exec.Command("sed", "-i", "s/fingerprint:enabled = .*/fingerprint:enabled = true/", hyprlockConf)
  if err := sedCmd.Run(); err != nil {
    return fmt.Errorf("failed to enable fingerprint: %w", err)
  }

  return nil
}

func Run(argv []string) {
  fmt.Printf("%sSetting up fingerprint scanner for authentication.\n\n%s", colorGreen, colorReset)

  // Install required packages
  fmt.Println("Installing required packages...")

  // Check if libfprint is installed (need to remove it before installing libfprint-git)
  checkCmd := exec.Command("hoopoo", "pkg", "present", "libfprint")
  if checkCmd.Run() == nil {
    fmt.Println("Removing libfprint (will be replaced by libfprint-git)...")
    removeCmd := exec.Command("sudo", "pacman", "-Rdd", "--noconfirm", "libfprint")
    removeCmd.Stdout = os.Stdout
    removeCmd.Stderr = os.Stderr
    if err := removeCmd.Run(); err != nil {
      fmt.Fprintf(os.Stderr, "warning: failed to remove libfprint: %v\n", err)
    }
  }

  // Install packages
  installCmd := exec.Command("hoopoo", "pkg", "add", "libfprint-git", "fprintd", "usbutils")
  installCmd.Stdout = os.Stdout
  installCmd.Stderr = os.Stderr
  if err := installCmd.Run(); err != nil {
    fmt.Fprintf(os.Stderr, "error: failed to install packages: %v\n", err)
    os.Exit(1)
  }

  // Check for fingerprint hardware
  if err := checkFingerprintHardware(); err != nil {
    os.Exit(1)
  }

  // Configure PAM
  if err := setupPAMConfig(); err != nil {
    fmt.Fprintf(os.Stderr, "error: %v\n", err)
    os.Exit(1)
  }

  // Add fingerprint icon to hyprlock
  if err := addHyprlockFingerprintIcon(); err != nil {
    fmt.Fprintf(os.Stderr, "error: %v\n", err)
    os.Exit(1)
  }

  // Enroll fingerprint
  fmt.Printf("%s\nLet's setup your right index finger as the first fingerprint.%s\n", colorGreen, colorReset)
  fmt.Println("Keep moving the finger around on sensor until the process completes.\n")

  enrollCmd := exec.Command("sudo", "fprintd-enroll", os.Getenv("USER"))
  enrollCmd.Stdin = os.Stdin
  enrollCmd.Stdout = os.Stdout
  enrollCmd.Stderr = os.Stderr

  if err := enrollCmd.Run(); err != nil {
    fmt.Printf("%s\nEnrollment failed. Please try again.%s\n", colorRed, colorReset)
    os.Exit(1)
  }

  fmt.Printf("%s\nFingerprint enrolled successfully!%s\n", colorGreen, colorReset)

  // Verify
  fmt.Println("\nNow let's verify that it's working correctly.\n")
  
  verifyCmd := exec.Command("fprintd-verify")
  verifyCmd.Stdin = os.Stdin
  verifyCmd.Stdout = os.Stdout
  verifyCmd.Stderr = os.Stderr

  if err := verifyCmd.Run(); err != nil {
    fmt.Printf("%s\nVerification failed. You may want to try enrolling again.%s\n", colorRed, colorReset)
    os.Exit(1)
  }

  fmt.Printf("%s\nPerfect! Fingerprint authentication is now configured.%s\n", colorGreen, colorReset)
  fmt.Println("You can use your fingerprint for sudo, polkit, and lock screen (Super + Escape).")
}
