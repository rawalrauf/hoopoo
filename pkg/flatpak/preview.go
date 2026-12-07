package flatpak

import (
  "fmt"
  "strings"
)

// Preview returns a human-readable summary for an app id.
func Preview(id string) string {
  var app App
  found := false

  if apps, err := Apps(); err == nil {
    for _, candidate := range apps {
      if candidate.ID == id {
        app = candidate
        found = true
        break
      }
    }
  }

  return formatPreview(id, app, found, Metadata(id))
}

func formatPreview(id string, app App, found bool, meta Meta) string {
  var b strings.Builder

  version := app.Version
  if !found || version == "" {
    version = "Not available"
  }

  summary := app.Description
  if summary == "" {
    summary = meta.Summary
  }
  if summary == "" {
    summary = "No description"
  }

  arch := app.Arch
  if arch == "" {
    arch = "Not available"
  }

  fmt.Fprintf(&b, "%-16s: %s\n", "ID", id)
  fmt.Fprintf(&b, "%-16s: %s\n", "Version", version)
  fmt.Fprintf(&b, "%-16s: %s\n", "Summary", summary)
  fmt.Fprintf(&b, "%-16s: %s\n", "Architecture", arch)

  homepage := meta.Homepage
  if homepage == "" {
    homepage = "Not provided"
  }
  fmt.Fprintf(&b, "%-16s: %s\n", "Homepage", homepage)

  license := meta.License
  if license == "" {
    license = "Not specified"
  }
  fmt.Fprintf(&b, "%-16s: %s\n", "License", license)

  if meta.Developer != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "Developer", meta.Developer)
  }

  verified := "No"
  if meta.Verified {
    verified = "Yes"
  }
  fmt.Fprintf(&b, "%-16s: %s\n", "Verified", verified)

  if !found {
    return b.String()
  }

  if app.DownloadSize != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "Download Size", app.DownloadSize)
  }
  if app.InstalledSize != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "Installed Size", app.InstalledSize)
  }
  if app.Branch != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "Branch", app.Branch)
  }
  if app.Runtime != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "Runtime", app.Runtime)
  }

  return b.String()
}
