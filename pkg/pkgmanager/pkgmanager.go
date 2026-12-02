// Package management utilities
package pkgmanager

import (
  "os"
  "os/exec"
  "strings"
)

// KeepSudoAlive keeps sudo session alive during long package installations
func KeepSudoAlive() error {
  cmd := exec.Command("hoopoo", "sudo", "keepalive")
  cmd.Stdout = os.Stdout
  cmd.Stderr = os.Stderr
  return cmd.Run()
}

// ShowDone displays completion message
func ShowDone() error {
  cmd := exec.Command("hoopoo", "show", "done")
  cmd.Stdout = os.Stdout
  cmd.Stderr = os.Stderr
  return cmd.Run()
}

// InstallPackages installs packages with pacman
func InstallPackages(packages []string) error {
  if len(packages) == 0 {
    return nil
  }

  // Keep sudo alive during installation
  if err := KeepSudoAlive(); err != nil {
    return err
  }

  args := append([]string{"-S", "--noconfirm"}, packages...)
  cmd := exec.Command("sudo", append([]string{"pacman"}, args...)...)
  cmd.Stdin = os.Stdin
  cmd.Stdout = os.Stdout
  cmd.Stderr = os.Stderr

  if err := cmd.Run(); err != nil {
    return err
  }

  return ShowDone()
}

// InstallAUR installs AUR packages with yay
func InstallAUR(packages []string) error {
  if len(packages) == 0 {
    return nil
  }

  // Keep sudo alive during installation
  if err := KeepSudoAlive(); err != nil {
    return err
  }

  // Add aur/ prefix to each package
  aurPackages := make([]string, len(packages))
  for i, pkg := range packages {
    aurPackages[i] = "aur/" + pkg
  }

  args := append([]string{"-S", "--noconfirm"}, aurPackages...)
  cmd := exec.Command("yay", args...)
  cmd.Stdin = os.Stdin
  cmd.Stdout = os.Stdout
  cmd.Stderr = os.Stderr

  if err := cmd.Run(); err != nil {
    return err
  }

  // Update file database
  updateCmd := exec.Command("sudo", "updatedb")
  updateCmd.Stdout = os.Stdout
  updateCmd.Stderr = os.Stderr
  updateCmd.Run() // Ignore errors

  return ShowDone()
}

// SelectPackagesWithFzf shows fzf interface for selecting packages from pacman
func SelectPackagesWithFzf() ([]string, error) {
  // List all packages
  listCmd := exec.Command("pacman", "-Slq")
  listOutput, err := listCmd.Output()
  if err != nil {
    return nil, err
  }

  // Run fzf with preview
  fzfCmd := exec.Command("fzf",
    "--multi",
    "--preview", "pacman -Sii {1}",
    "--preview-label", "alt-p: toggle description, alt-j/k: scroll, tab: multi-select",
    "--preview-label-pos", "bottom",
    "--preview-window", "down:65%:wrap",
    "--bind", "alt-p:toggle-preview",
    "--bind", "alt-d:preview-half-page-down,alt-u:preview-half-page-up",
    "--bind", "alt-k:preview-up,alt-j:preview-down",
    "--color", "pointer:green,marker:green",
  )
  fzfCmd.Stdin = strings.NewReader(string(listOutput))
  fzfCmd.Stderr = os.Stderr

  output, err := fzfCmd.Output()
  if err != nil {
    return nil, err
  }

  // Parse selected packages
  selected := strings.TrimSpace(string(output))
  if selected == "" {
    return nil, nil
  }

  return strings.Split(selected, "\n"), nil
}

// SelectAURWithFzf shows fzf interface for selecting AUR packages
func SelectAURWithFzf() ([]string, error) {
  // List all AUR packages
  listCmd := exec.Command("yay", "-Slqa")
  listOutput, err := listCmd.Output()
  if err != nil {
    return nil, err
  }

  // Run fzf with preview
  fzfCmd := exec.Command("fzf",
    "--multi",
    "--preview", "yay -Siia {1}",
    "--preview-label", "alt-p: toggle description, alt-b/B: toggle PKGBUILD, alt-j/k: scroll, tab: multi-select",
    "--preview-label-pos", "bottom",
    "--preview-window", "down:65%:wrap",
    "--bind", "alt-p:toggle-preview",
    "--bind", "alt-d:preview-half-page-down,alt-u:preview-half-page-up",
    "--bind", "alt-k:preview-up,alt-j:preview-down",
    "--bind", "alt-b:change-preview:yay -Gpa {1} | tail -n +5",
    "--bind", "alt-B:change-preview:yay -Siia {1}",
    "--color", "pointer:green,marker:green",
  )
  fzfCmd.Stdin = strings.NewReader(string(listOutput))
  fzfCmd.Stderr = os.Stderr

  output, err := fzfCmd.Output()
  if err != nil {
    return nil, err
  }

  // Parse selected packages
  selected := strings.TrimSpace(string(output))
  if selected == "" {
    return nil, nil
  }

  return strings.Split(selected, "\n"), nil
}
