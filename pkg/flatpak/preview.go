package flatpak

import (
  "fmt"
  "os/exec"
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

  // Add description at the bottom if available
  if meta.Description != "" {
    fmt.Fprintf(&b, "\n%s\n", meta.Description)
  }

  return b.String()
}

// InstalledPreview returns formatted preview for an installed flatpak app.
// Uses flatpak info for accurate local metadata, supplemented with AppStream.
func InstalledPreview(id string) string {
  out, err := exec.Command("flatpak", "info", id).Output()
  if err != nil {
    return fmt.Sprintf("Error: %v\n", err)
  }

  var b strings.Builder
  lines := strings.Split(string(out), "\n")

  // Parse flatpak info output
  var version, summary, arch, branch, license, origin, installedSize, runtime string
  
  for i, line := range lines {
    if i == 0 && strings.Contains(line, " - ") {
      // First line is "Name - Summary"
      parts := strings.SplitN(line, " - ", 2)
      if len(parts) == 2 {
        summary = strings.TrimSpace(parts[1])
      }
      continue
    }

    line = strings.TrimSpace(line)
    if line == "" {
      continue
    }

    // Parse "Key: Value" format
    if idx := strings.Index(line, ":"); idx > 0 {
      key := strings.TrimSpace(line[:idx])
      value := strings.TrimSpace(line[idx+1:])

      switch key {
      case "Arch":
        arch = value
      case "Branch":
        branch = value
      case "Version":
        version = value
      case "License":
        license = value
      case "Origin":
        origin = value
      case "Installed Size":
        installedSize = value
      case "Runtime":
        runtime = value
      }
    }
  }

  // Get AppStream metadata for additional fields
  meta := Metadata(id)
  if meta.Summary != "" && summary == "" {
    summary = meta.Summary
  }

  // Format output (matching formatPreview field order)
  fmt.Fprintf(&b, "%-16s: %s\n", "ID", id)
  
  if version != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "Version", version)
  } else {
    fmt.Fprintf(&b, "%-16s: %s\n", "Version", "Not available")
  }
  
  if summary != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "Summary", summary)
  } else {
    fmt.Fprintf(&b, "%-16s: %s\n", "Summary", "No description")
  }
  
  if arch != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "Architecture", arch)
  } else {
    fmt.Fprintf(&b, "%-16s: %s\n", "Architecture", "Not available")
  }

  // AppStream fields
  if meta.Homepage != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "Homepage", meta.Homepage)
  } else {
    fmt.Fprintf(&b, "%-16s: %s\n", "Homepage", "Not provided")
  }

  if license != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "License", license)
  } else if meta.License != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "License", meta.License)
  } else {
    fmt.Fprintf(&b, "%-16s: %s\n", "License", "Not specified")
  }

  if meta.Developer != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "Developer", meta.Developer)
  }

  verified := "No"
  if meta.Verified {
    verified = "Yes"
  }
  fmt.Fprintf(&b, "%-16s: %s\n", "Verified", verified)

  // Local installation fields
  if installedSize != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "Installed Size", installedSize)
  }
  
  if branch != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "Branch", branch)
  }
  
  if runtime != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "Runtime", runtime)
  }

  if origin != "" {
    fmt.Fprintf(&b, "%-16s: %s\n", "Origin", origin)
  }

  // Add description at the bottom if available
  if meta.Description != "" {
    fmt.Fprintf(&b, "\n%s\n", meta.Description)
  }

  return b.String()
}
