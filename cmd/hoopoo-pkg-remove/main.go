package main

// hoopoo:summary=Show a fuzzy-finder TUI for picking installed packages to remove.
// hoopoo:requires-sudo=true

import (
  "bytes"
  "fmt"
  "os"
  "os/exec"
  "strings"
)

func main() {
  // Setup pipe: yay -Qqe | fzf  (explicitly installed packages)
  listCmd := exec.Command("yay", "-Qqe")

  fzfCmd := exec.Command("fzf",
    "--multi",
    "--preview", "yay -Qi {1}",
    "--preview-label", "alt-p: toggle description, alt-j/k: scroll, tab: multi-select",
    "--preview-label-pos", "bottom",
    "--preview-window", "down:65%:wrap",
    "--bind", "alt-p:toggle-preview",
    "--bind", "alt-d:preview-half-page-down,alt-u:preview-half-page-up",
    "--bind", "alt-k:preview-up,alt-j:preview-down",
    "--color", "pointer:red,marker:red",
  )

  // Pipe package list directly to fzf
  fzfCmd.Stdin, _ = listCmd.StdoutPipe()
  fzfCmd.Stderr = os.Stderr

  // Capture fzf output
  var out bytes.Buffer
  fzfCmd.Stdout = &out

  // Start both immediately for fastest fzf startup
  if err := listCmd.Start(); err != nil {
    fmt.Fprintf(os.Stderr, "error starting yay: %v\n", err)
    os.Exit(1)
  }

  if err := fzfCmd.Start(); err != nil {
    fmt.Fprintf(os.Stderr, "error starting fzf: %v\n", err)
    os.Exit(1)
  }

  // Wait for fzf to complete
  if err := fzfCmd.Wait(); err != nil {
    // User cancelled or no selection
    os.Exit(0)
  }

  pkgNames := strings.TrimSpace(out.String())
  if pkgNames == "" {
    os.Exit(0)
  }

  // Keep sudo alive
  exec.Command("hoopoo", "sudo", "keepalive").Run()

  // Remove packages (with dependencies and config)
  packages := strings.Split(pkgNames, "\n")
  args := append([]string{"pacman", "-Rns", "--noconfirm"}, packages...)
  removeCmd := exec.Command("sudo", args...)
  removeCmd.Stdin = os.Stdin
  removeCmd.Stdout = os.Stdout
  removeCmd.Stderr = os.Stderr

  if err := removeCmd.Run(); err != nil {
    fmt.Fprintf(os.Stderr, "error removing packages: %v\n", err)
    exec.Command("hoopoo", "show", "done", "1").Run()
    os.Exit(1)
  }

  // Show done message
  exec.Command("hoopoo", "show", "done").Run()
}
