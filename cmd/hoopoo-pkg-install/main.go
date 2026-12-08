package main

// hoopoo:summary=Show a fuzzy-finder TUI for picking new Arch and OPR packages to install.
// hoopoo:requires-sudo=true

import (
  "fmt"
  "os"
  "os/exec"
  "strings"
)

func main() {
  // Setup pipe: pacman -Slq | fzf
  listCmd := exec.Command("pacman", "-Slq")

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

  // Pipe pacman output directly to fzf
  fzfCmd.Stdin, _ = listCmd.StdoutPipe()
  fzfCmd.Stderr = os.Stderr

  // Start both simultaneously for fastest fzf startup
  if err := listCmd.Start(); err != nil {
    fmt.Fprintf(os.Stderr, "error starting pacman: %v\n", err)
    os.Exit(1)
  }

  // Start fzf immediately (Output() starts it internally)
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

  // Install packages
  packages := strings.Split(pkgNames, "\n")
  args := append([]string{"pacman", "-S", "--noconfirm"}, packages...)
  installCmd := exec.Command("sudo", args...)
  installCmd.Stdin = os.Stdin
  installCmd.Stdout = os.Stdout
  installCmd.Stderr = os.Stderr

  if err := installCmd.Run(); err != nil {
    fmt.Fprintf(os.Stderr, "error installing packages: %v\n", err)
    os.Exit(1)
  }
}
