// hoopoo:summary=Show a fuzzy-finder TUI for picking new AUR packages to install.
// hoopoo:requires-sudo=true

package cmd_pkg_aur_install

import (
  "bytes"
  "fmt"
  "os"
  "os/exec"
  "strings"
)

func Run(argv []string) {
  // Setup pipe: yay -Slqa | fzf
  listCmd := exec.Command("yay", "-Slqa")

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

  // Pipe yay output directly to fzf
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

  // Start sudo keepalive in background (AUR compilation can be slow)
  sudoCmd := exec.Command("hoopoo", "sudo", "keepalive")
  if err := sudoCmd.Start(); err != nil {
    fmt.Fprintf(os.Stderr, "warning: failed to start sudo keepalive: %v\n", err)
  }
  defer func() {
    if sudoCmd.Process != nil {
      sudoCmd.Process.Kill()
    }
  }()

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
}
