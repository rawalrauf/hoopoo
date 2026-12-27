// hoopoo:summary=Set up FIDO2 authentication for sudo and polkit.
// hoopoo:requires-sudo=true

package cmd_setup_security_fido2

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

func checkFido2Hardware() error {
  cmd := exec.Command("fido2-token", "-L")
  output, err := cmd.CombinedOutput()
  
  if err != nil || len(strings.TrimSpace(string(output))) == 0 {
    fmt.Printf("%s\nNo FIDO2 device detected. Please plug it in (you may need to unlock it as well).%s\n", colorRed, colorReset)
    return fmt.Errorf("no FIDO2 device found")
  }
  
  return nil
}

func setupPAMConfig() error {
  // Configure sudo
  checkCmd := exec.Command("grep", "-q", "pam_u2f.so", "/etc/pam.d/sudo")
  if err := checkCmd.Run(); err != nil {
    fmt.Println("Configuring sudo for FIDO2 authentication...")
    sedCmd := exec.Command("sudo", "sed", "-i", "1i auth    sufficient pam_u2f.so cue authfile=/etc/fido2/fido2", "/etc/pam.d/sudo")
    sedCmd.Stdout = os.Stdout
    sedCmd.Stderr = os.Stderr
    if err := sedCmd.Run(); err != nil {
      return fmt.Errorf("failed to configure sudo: %w", err)
    }
  }

  // Check if polkit-1 exists
  if _, err := os.Stat("/etc/pam.d/polkit-1"); err == nil {
    // File exists, check if already configured
    checkCmd := exec.Command("grep", "-q", "pam_u2f.so", "/etc/pam.d/polkit-1")
    if err := checkCmd.Run(); err != nil {
      fmt.Println("Configuring polkit for FIDO2 authentication...")
      sedCmd := exec.Command("sudo", "sed", "-i", "1i auth      sufficient pam_u2f.so cue authfile=/etc/fido2/fido2", "/etc/pam.d/polkit-1")
      sedCmd.Stdout = os.Stdout
      sedCmd.Stderr = os.Stderr
      if err := sedCmd.Run(); err != nil {
        return fmt.Errorf("failed to configure polkit: %w", err)
      }
    }
  } else {
    // File doesn't exist, create it
    fmt.Println("Creating polkit configuration with FIDO2 authentication...")
    polkitConfig := `auth      sufficient pam_u2f.so cue authfile=/etc/fido2/fido2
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

func Run(argv []string) {
  fmt.Printf("%sSetting up FIDO2 device for authentication.\n\n%s", colorGreen, colorReset)

  // Install required packages
  fmt.Println("Installing required packages...")
  installCmd := exec.Command("hoopoo", "pkg", "add", "libfido2", "pam-u2f")
  installCmd.Stdout = os.Stdout
  installCmd.Stderr = os.Stderr
  if err := installCmd.Run(); err != nil {
    fmt.Fprintf(os.Stderr, "error: failed to install packages: %v\n", err)
    os.Exit(1)
  }

  // Check for FIDO2 hardware
  if err := checkFido2Hardware(); err != nil {
    os.Exit(1)
  }

  // Create the pamu2fcfg file
  if _, err := os.Stat("/etc/fido2/fido2"); os.IsNotExist(err) {
    // Create directory
    mkdirCmd := exec.Command("sudo", "mkdir", "-p", "/etc/fido2")
    mkdirCmd.Stdout = os.Stdout
    mkdirCmd.Stderr = os.Stderr
    if err := mkdirCmd.Run(); err != nil {
      fmt.Fprintf(os.Stderr, "error: failed to create /etc/fido2 directory: %v\n", err)
      os.Exit(1)
    }

    fmt.Printf("%s\nLet's setup your device by confirming on the device now.%s\n", colorGreen, colorReset)
    fmt.Println("Touch your FIDO2 key when it lights up...\n")

    // Run pamu2fcfg
    pamu2fcfgCmd := exec.Command("pamu2fcfg")
    pamu2fcfgCmd.Stdin = os.Stdin
    pamu2fcfgCmd.Stderr = os.Stderr
    output, err := pamu2fcfgCmd.Output()
    
    if err != nil {
      fmt.Printf("%s\nFIDO2 registration failed. Please try again.%s\n", colorRed, colorReset)
      os.Exit(1)
    }

    // Write to /tmp/fido2 first, then move with sudo
    if err := os.WriteFile("/tmp/fido2", output, 0644); err != nil {
      fmt.Fprintf(os.Stderr, "error: failed to write temp file: %v\n", err)
      os.Exit(1)
    }

    mvCmd := exec.Command("sudo", "mv", "/tmp/fido2", "/etc/fido2/fido2")
    mvCmd.Stdout = os.Stdout
    mvCmd.Stderr = os.Stderr
    if err := mvCmd.Run(); err != nil {
      fmt.Fprintf(os.Stderr, "error: failed to move config file: %v\n", err)
      os.Exit(1)
    }

    fmt.Printf("%sFIDO2 device registered successfully!%s\n", colorGreen, colorReset)
  } else {
    fmt.Println("FIDO2 device already registered.")
  }

  // Configure PAM
  if err := setupPAMConfig(); err != nil {
    fmt.Fprintf(os.Stderr, "error: %v\n", err)
    os.Exit(1)
  }

  // Test with sudo
  fmt.Println("\nTesting FIDO2 authentication with sudo...")
  fmt.Println("Touch your FIDO2 key when prompted.\n")

  testCmd := exec.Command("sudo", "echo", "FIDO2 authentication test successful")
  testCmd.Stdin = os.Stdin
  testCmd.Stdout = os.Stdout
  testCmd.Stderr = os.Stderr

  if err := testCmd.Run(); err != nil {
    fmt.Printf("%s\nVerification failed. You may want to check your configuration.%s\n", colorRed, colorReset)
    os.Exit(1)
  }

  fmt.Printf("%s\nPerfect! FIDO2 authentication is now configured.%s\n", colorGreen, colorReset)
  fmt.Println("You can use your FIDO2 key for sudo and polkit authentication.")
}
