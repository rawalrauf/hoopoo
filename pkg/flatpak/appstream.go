package flatpak

import (
  "compress/gzip"
  "encoding/json"
  "encoding/xml"
  "os"
  "os/exec"
  "path/filepath"
  "strings"
  "time"

  "hoopoo/pkg/system/paths"
)

const (
  appstreamTTL = 24 * time.Hour
  apiBase      = "https://flathub.org/api/v2/appstream/"
)

// Meta is the extra AppStream metadata not provided by flatpak remote-ls.
type Meta struct {
  ID        string `json:"id"`
  Summary   string `json:"summary"`
  Developer string `json:"developer"`
  License   string `json:"license"`
  Homepage  string `json:"homepage"`
  Verified  bool   `json:"verified"`
}

type localized struct {
  Lang  string `xml:"lang,attr"`
  Value string `xml:",chardata"`
}

type catalogComponent struct {
  ID             string      `xml:"id"`
  Summaries      []localized `xml:"summary"`
  DeveloperName  string      `xml:"developer_name"`
  ProjectLicense string      `xml:"project_license"`
  Urls           []struct {
    Type  string `xml:"type,attr"`
    Value string `xml:",chardata"`
  } `xml:"url"`
  Customs []struct {
    Key   string `xml:"key,attr"`
    Value string `xml:",chardata"`
  } `xml:"custom>value"`
}

// Metadata returns AppStream metadata for an app id. It is served from a cache
// built out of the local Flathub catalog, falling back to the Flathub API.
func Metadata(id string) Meta {
  if meta, ok := loadMetadata()[id]; ok {
    return meta
  }
  return fetchMetadata(id)
}

func loadMetadata() map[string]Meta {
  cachePath := filepath.Join(cacheDir(), "appstream.json")

  if info, err := os.Stat(cachePath); err == nil && time.Since(info.ModTime()) < appstreamTTL {
    if meta, err := readMetadata(cachePath); err == nil {
      return meta
    }
  }

  meta := buildMetadata()
  if data, err := json.Marshal(meta); err == nil {
    writeCache(cachePath, data)
  }
  return meta
}

func readMetadata(path string) (map[string]Meta, error) {
  data, err := os.ReadFile(path)
  if err != nil {
    return nil, err
  }

  var meta map[string]Meta
  if err := json.Unmarshal(data, &meta); err != nil {
    return nil, err
  }
  return meta, nil
}

func buildMetadata() map[string]Meta {
  meta := make(map[string]Meta)

  patterns := []string{
    "/var/lib/flatpak/appstream/" + remote + "/*/active/appstream.xml.gz",
    filepath.Join(paths.UserData(), "flatpak/appstream", remote, "*/active/appstream.xml.gz"),
  }

  for _, pattern := range patterns {
    files, _ := filepath.Glob(pattern)
    for _, file := range files {
      parseCatalog(file, meta)
    }
  }

  return meta
}

func parseCatalog(path string, meta map[string]Meta) {
  file, err := os.Open(path)
  if err != nil {
    return
  }
  defer file.Close()

  gz, err := gzip.NewReader(file)
  if err != nil {
    return
  }
  defer gz.Close()

  dec := xml.NewDecoder(gz)
  for {
    tok, err := dec.Token()
    if err != nil {
      return
    }

    se, ok := tok.(xml.StartElement)
    if !ok || se.Name.Local != "component" {
      continue
    }

    var component catalogComponent
    if err := dec.DecodeElement(&component, &se); err != nil {
      continue
    }

    if m := componentMeta(component); m.ID != "" {
      meta[m.ID] = m
    }
  }
}

func componentMeta(component catalogComponent) Meta {
  meta := Meta{
    ID:        strings.TrimSpace(component.ID),
    Summary:   pickDefault(component.Summaries),
    Developer: strings.TrimSpace(component.DeveloperName),
    License:   strings.TrimSpace(component.ProjectLicense),
  }

  for _, url := range component.Urls {
    if url.Type == "homepage" {
      meta.Homepage = strings.TrimSpace(url.Value)
      break
    }
  }

  for _, value := range component.Customs {
    if value.Key == "flathub::verification::verified" {
      meta.Verified = strings.TrimSpace(value.Value) == "true"
      break
    }
  }

  return meta
}

func pickDefault(values []localized) string {
  for _, value := range values {
    if value.Lang == "" {
      return strings.TrimSpace(value.Value)
    }
  }
  if len(values) > 0 {
    return strings.TrimSpace(values[0].Value)
  }
  return ""
}

func fetchMetadata(id string) Meta {
  cachePath := filepath.Join(cacheDir(), "appstream", id+".json")
  if data, err := os.ReadFile(cachePath); err == nil {
    var meta Meta
    if json.Unmarshal(data, &meta) == nil {
      return meta
    }
  }

  output, err := exec.Command("curl", "-sf", "--max-time", "3", apiBase+id).Output()
  if err != nil {
    return Meta{ID: id}
  }

  var api struct {
    Summary        string `json:"summary"`
    DeveloperName  string `json:"developer_name"`
    ProjectLicense string `json:"project_license"`
    Urls           struct {
      Homepage string `json:"homepage"`
    } `json:"urls"`
    Metadata struct {
      Verified bool `json:"flathub::verification::verified"`
    } `json:"metadata"`
  }
  if err := json.Unmarshal(output, &api); err != nil {
    return Meta{ID: id}
  }

  meta := Meta{
    ID:        id,
    Summary:   api.Summary,
    Developer: api.DeveloperName,
    License:   api.ProjectLicense,
    Homepage:  api.Urls.Homepage,
    Verified:  api.Metadata.Verified,
  }

  if data, err := json.Marshal(meta); err == nil {
    writeCache(cachePath, data)
  }
  return meta
}
