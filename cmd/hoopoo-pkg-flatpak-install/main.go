// hoopoo:summary=Install Flatpak applications from Flathub.
// hoopoo:group=pkg
// hoopoo:name=flatpak install

package main

import (
  "fmt"
  "os"
  "os/exec"
  "sort"
  "strings"

  "hoopoo/pkg/flatpak"
)

func main() {
  if len(os.Args) >= 2 && os.Args[1] == "--list" {
    list()
    return
  }

  if len(os.Args) >= 3 && os.Args[1] == "--preview" {
    fmt.Print(flatpak.Preview(os.Args[2]))
    return
  }

  run()
}

// list is the live producer piped into fzf. Keeping the load in a child lets
// the parent block in fzf.Output() so fzf takes over the terminal immediately.
func list() {
  apps, err := flatpak.Apps()
  if err != nil {
    fmt.Fprintf(os.Stderr, "error: failed to list flatpak apps: %v\n", err)
    os.Exit(1)
  }

  sort.Slice(apps, func(i, j int) bool {
    return strings.ToLower(displayName(apps[i])) < strings.ToLower(displayName(apps[j]))
  })

  for _, app := range apps {
    fmt.Printf("%s\t%s\n", displayName(app), app.ID)
  }
}

func run() {
  self, err := os.Executable()
  if err != nil {
    self = os.Args[0]
  }

  listCmd := exec.Command(self, "--list")

  fzfCmd := exec.Command("fzf",
    "--multi",
    "--delimiter=\t",
    "--with-nth=1",
    "--preview", self+" --preview {2}",
    "--preview-label", "alt-p: toggle, alt-j/k: scroll, tab: select",
    "--preview-label-pos", "bottom",
    "--preview-window", "down:65%:wrap",
    "--bind", "alt-p:toggle-preview",
    "--bind", "alt-d:preview-half-page-down,alt-u:preview-half-page-up",
    "--bind", "alt-k:preview-up,alt-j:preview-down",
    "--color", "pointer:green,marker:green",
  )

  // Pipe the list straight into fzf, like pkg install / aur install.
  fzfCmd.Stdin, _ = listCmd.StdoutPipe()
  fzfCmd.Stderr = os.Stderr
  listCmd.Stderr = os.Stderr

  if err := listCmd.Start(); err != nil {
    fmt.Fprintf(os.Stderr, "error: failed to list flatpak apps: %v\n", err)
    os.Exit(1)
  }

  output, err := fzfCmd.Output()
  if err != nil {
    os.Exit(130) // cancelled: skip the presentation "done" screen
  }

  selectionStr := strings.TrimSpace(string(output))
  if selectionStr == "" {
    os.Exit(130)
  }

  for _, line := range strings.Split(selectionStr, "\n") {
    if line == "" {
      continue
    }

    parts := strings.Split(line, "\t")
    if len(parts) < 2 {
      continue
    }

    appName := parts[0]
    appID := parts[1]

    fmt.Printf("\nInstalling: %s\n\n", appName)

    install := exec.Command("flatpak", "install", "flathub", appID, "-y")
    install.Stdout = os.Stdout
    install.Stderr = os.Stderr
    install.Stdin = os.Stdin

    if err := install.Run(); err != nil {
      fmt.Fprintf(os.Stderr, "error: failed to install %s: %v\n", appName, err)
    }
  }
}

func displayName(app flatpak.App) string {
  if app.Name != "" {
    return app.Name
  }
  return app.ID
}
