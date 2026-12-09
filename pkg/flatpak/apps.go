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
