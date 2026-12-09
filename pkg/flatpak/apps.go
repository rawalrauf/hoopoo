// Flatpak app listing and metadata caching

package flatpak

import (
  "encoding/json"
  "os"
  "os/exec"
  "path/filepath"
  "strings"
  "time"

  "hoopoo/pkg/system/paths"
)

const (
  remote      = "flathub"
  appsTTL     = 24 * time.Hour
  listColumns = "application,name,description,version,download-size,installed-size,runtime,arch,branch,origin"
)

type App struct {
  ID            string `json:"application_id"`
  Name          string `json:"name"`
  Description   string `json:"description"`
  Version       string `json:"version"`
  DownloadSize  string `json:"download_size"`
  InstalledSize string `json:"installed_size"`
  Runtime       string `json:"runtime"`
  Arch          string `json:"arch"`
  Branch        string `json:"branch"`
  Origin        string `json:"origin"`
}

// Apps returns the Flathub application list, cached on disk for a day.
func Apps() ([]App, error) {
  cachePath := filepath.Join(cacheDir(), "apps.json")

  cached := true
  if info, err := os.Stat(cachePath); err == nil {
    if time.Since(info.ModTime()) < appsTTL {
      if apps, err := readApps(cachePath); err == nil {
        return apps, nil
      }
    }
    cached = false // stale cache: refresh from the remote
  }

  data, err := remoteLs(cached)
  if err != nil {
    data, err = remoteLs(!cached)
  }
  if err != nil {
    if apps, cacheErr := readApps(cachePath); cacheErr == nil {
      return apps, nil
    }
    return nil, err
  }

  var apps []App
  if err := json.Unmarshal(data, &apps); err != nil {
    return nil, err
  }

  writeCache(cachePath, data)
  return apps, nil
}

func remoteLs(cached bool) ([]byte, error) {
  args := []string{"remote-ls", remote, "--app", "--json", "--columns=" + listColumns}
  if cached {
    args = append(args, "--cached")
  }
  return exec.Command("flatpak", args...).Output()
}

func readApps(path string) ([]App, error) {
  data, err := os.ReadFile(path)
  if err != nil {
    return nil, err
  }

  var apps []App
  if err := json.Unmarshal(data, &apps); err != nil {
    return nil, err
  }
  return apps, nil
}

func cacheDir() string {
  return filepath.Join(paths.Cache(), "flatpak")
}

func writeCache(path string, data []byte) error {
  if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
    return err
  }
  return os.WriteFile(path, data, 0644)
}

// HasInstalledApps checks if any flatpak applications are installed
func HasInstalledApps() bool {
  out, err := exec.Command("flatpak", "list", "--app", "--columns=application").Output()
  if err != nil {
    return false
  }
  return len(strings.TrimSpace(string(out))) > 0
}

// InstalledApps returns all currently installed flatpak applications
func InstalledApps() ([]App, error) {
  // flatpak list uses different column names than remote-ls:
  // - "size" instead of "installed-size" and "download-size"
  installedColumns := "application,name,description,version,size,runtime,arch,branch,origin"
  
  out, err := exec.Command("flatpak", "list", "--app", "--columns="+installedColumns).Output()
  if err != nil {
    return nil, err
  }

  var apps []App
  lines := strings.Split(string(out), "\n")
  for _, line := range lines {
    line = strings.TrimSpace(line)
    if line == "" {
      continue
    }

    // Parse tab-separated columns
    parts := strings.Split(line, "\t")
    if len(parts) < 2 {
      continue
    }

    app := App{
      ID:   parts[0],
      Name: parts[1],
    }
    if len(parts) >= 3 {
      app.Description = parts[2]
    }
    if len(parts) >= 4 {
      app.Version = parts[3]
    }
    if len(parts) >= 5 {
      app.InstalledSize = parts[4] // "size" column maps to InstalledSize
    }
    if len(parts) >= 6 {
      app.Runtime = parts[5]
    }
    if len(parts) >= 7 {
      app.Arch = parts[6]
    }
    if len(parts) >= 8 {
      app.Branch = parts[7]
    }
    if len(parts) >= 9 {
      app.Origin = parts[8]
    }

    apps = append(apps, app)
  }

  return apps, nil
}
