// hoopoo:summary=Install Flatpak applications from Flathub.
// hoopoo:group=pkg
// hoopoo:name=flatpak install

package cmd_pkg_flatpak_install

import (
  "bytes"
  "fmt"
  "os"
  "os/exec"
  "sort"
  "strings"

  "hoopoo/pkg/flatpak"
)

func Run(argv []string) {
  // --list mode: output apps for piping to fzf
  if (len(argv)+1) >= 2 && argv[0] == "--list" {
    apps, err := flatpak.Apps()
    if err != nil {
      os.Exit(1)
    }

    sort.Slice(apps, func(i, j int) bool {
      return strings.ToLower(displayName(apps[i])) < strings.ToLower(displayName(apps[j]))
    })

    for _, app := range apps {
      fmt.Printf("%s\t%s\n", displayName(app), app.ID)
    }
    return
  }

  // --preview mode: show app details
  if (len(argv)+1) >= 3 && argv[0] == "--preview" {
    fmt.Print(flatpak.Preview(argv[1]))
    return
  }

  // Setup pipe: hoopoo pkg flatpak install --list | fzf
  listCmd := exec.Command("hoopoo", "pkg", "flatpak", "install", "--list")

  fzfCmd := exec.Command("fzf",
    "--multi",
    "--delimiter=\t",
    "--with-nth=1",
    "--preview", "hoopoo pkg flatpak install --preview {2}",
    "--preview-label", "alt-p: toggle, alt-j/k: scroll, tab: select",
    "--preview-label-pos", "bottom",
    "--preview-window", "down:65%",
    "--bind", "alt-p:toggle-preview",
    "--bind", "alt-d:preview-half-page-down,alt-u:preview-half-page-up",
    "--bind", "alt-k:preview-up,alt-j:preview-down",
    "--color", "pointer:green,marker:green",
  )

  // Pipe list output directly to fzf
  fzfCmd.Stdin, _ = listCmd.StdoutPipe()
  fzfCmd.Stderr = os.Stderr
  
  var out bytes.Buffer
  fzfCmd.Stdout = &out

  // Start both immediately for fastest fzf startup
  if err := listCmd.Start(); err != nil {
    fmt.Fprintf(os.Stderr, "error starting list command: %v\n", err)
    os.Exit(1)
  }

  if err := fzfCmd.Start(); err != nil {
    fmt.Fprintf(os.Stderr, "error starting fzf: %v\n", err)
    os.Exit(1)
  }

  // Wait for fzf to complete
  if err := fzfCmd.Wait(); err != nil {
    os.Exit(0) // User cancelled
  }

  selectionStr := strings.TrimSpace(out.String())
  if selectionStr == "" {
    os.Exit(0)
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
