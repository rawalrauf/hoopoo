package main

// hoopoo:summary=Show a fuzzy-finder TUI for picking new AUR packages to install.
// hoopoo:requires-sudo=true

import (
  "fmt"
  "os"
  "os/exec"
  "strings"
)

func main() {
  // List all AUR packages
  listCmd := exec.Command("yay", "-Slqa")
  listOutput, err := listCmd.Output()
  if err != nil {
    fmt.Fprintf(os.Stderr, "error listing AUR packages: %v\n", err)
    os.Exit(1)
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
  fzfCmd.Stdout = os.Stdout
  fzfCmd.Stderr = os.Stderr

  output, err := fzfCmd.Output()
  if err != nil {
    // User cancelled or no selection
    os.Exit(0)
  }

  pkgNames := strings.TrimSpace(string(output))
  if pkgNames == "" {
    os.Exit(0)
  }

  // Keep sudo alive
  exec.Command("hoopoo", "sudo", "keepalive").Run()

  // Add aur/ prefix and install
  packages := strings.Split(pkgNames, "\n")
  aurPackages := make([]string, len(packages))
  for i, pkg := range packages {
    aurPackages[i] = "aur/" + pkg
  }

  args := append([]string{"-S", "--noconfirm"}, aurPackages...)
  installCmd := exec.Command("yay", args...)
  installCmd.Stdin = os.Stdin
  installCmd.Stdout = os.Stdout
  installCmd.Stderr = os.Stderr

  if err := installCmd.Run(); err != nil {
    fmt.Fprintf(os.Stderr, "error installing AUR packages: %v\n", err)
    os.Exit(1)
  }

  // Update file database
  exec.Command("sudo", "updatedb").Run()

  // Show done
  exec.Command("hoopoo", "show", "done").Run()
}
