// hoopoo:summary=Remove installed Flatpak applications.
// hoopoo:group=pkg
// hoopoo:name=flatpak remove

package main

import (
  "bytes"
  "fmt"
  "os"
  "os/exec"
  "sort"
  "strings"
)

type installedApp struct {
  ID   string
  Name string
}

func main() {
  // --list mode: output installed apps for piping to fzf
  if len(os.Args) >= 2 && os.Args[1] == "--list" {
    apps, err := getInstalledApps()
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
  if len(os.Args) >= 3 && os.Args[1] == "--preview" {
    appID := os.Args[2]
    out, err := exec.Command("flatpak", "info", appID).Output()
    if err == nil {
      fmt.Print(string(out))
    }
    return
  }

  // Setup pipe: hoopoo-pkg-flatpak-remove --list | fzf
  listCmd := exec.Command("hoopoo-pkg-flatpak-remove", "--list")

  fzfCmd := exec.Command("fzf",
    "--multi",
    "--delimiter=\t",
    "--with-nth=1",
    "--preview", "hoopoo-pkg-flatpak-remove --preview {2}",
    "--preview-label", "alt-p: toggle, alt-j/k: scroll, tab: select",
    "--preview-label-pos", "bottom",
    "--preview-window", "down:65%:wrap",
    "--bind", "alt-p:toggle-preview",
    "--bind", "alt-d:preview-half-page-down,alt-u:preview-half-page-up",
    "--bind", "alt-k:preview-up,alt-j:preview-down",
    "--color", "pointer:red,marker:red",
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

    fmt.Printf("\nRemoving: %s\n\n", appName)

    remove := exec.Command("flatpak", "uninstall", appID, "-y")
    remove.Stdout = os.Stdout
    remove.Stderr = os.Stderr
    remove.Stdin = os.Stdin

    if err := remove.Run(); err != nil {
      fmt.Fprintf(os.Stderr, "error: failed to remove %s: %v\n", appName, err)
    }
  }

  // Show done message
  exec.Command("hoopoo", "show", "done").Run()
}

func getInstalledApps() ([]installedApp, error) {
  // Use flatpak list --app --columns to get installed apps
  out, err := exec.Command("flatpak", "list", "--app", "--columns=application,name").Output()
  if err != nil {
    return nil, err
  }

  var apps []installedApp
  lines := strings.Split(string(out), "\n")
  for _, line := range lines {
    line = strings.TrimSpace(line)
    if line == "" {
      continue
    }

    // Split by tab
    parts := strings.Split(line, "\t")
    if len(parts) < 1 {
      continue
    }

    app := installedApp{
      ID: parts[0],
    }
    if len(parts) >= 2 {
      app.Name = parts[1]
    }

    apps = append(apps, app)
  }

  return apps, nil
}

func displayName(app installedApp) string {
  if app.Name != "" {
    return app.Name
  }
  return app.ID
}
