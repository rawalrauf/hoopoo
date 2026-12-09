// Progress state management and restoration

package progress

import (
  "encoding/json"
  "os"
  "path/filepath"
  "sort"
  "strconv"
  "strings"

  "hoopoo/pkg/system/paths"
  "hoopoo/pkg/system/process"
)

func progressDir() string {
  return filepath.Join(paths.Runtime(), "progress")
}

type State struct {
  NotifID string `json:"notif_id"`
  Percent int    `json:"percent"`
  Title   string `json:"title"`
  Icon    string `json:"icon"`
  Glyph   string `json:"glyph"`
}

// SaveState records an operation whose notification was dismissed so waybar can show it
func SaveState(id string, percent int, title, glyph, icon string) error {
  dir := progressDir()
  os.MkdirAll(dir, 0755)

  state := State{
    NotifID: id,
    Percent: percent,
    Title:   title,
    Icon:    icon,
    Glyph:   glyph,
  }

  data, err := json.Marshal(state)
  if err != nil {
    return err
  }

  return os.WriteFile(filepath.Join(progressDir(), id+".state"), data, 0644)
}

// ClearState removes the state file for an id (no waybar signal)
func ClearState(id string) {
  os.Remove(filepath.Join(progressDir(), id+".state"))
}

// WriteSignalFile maps a restored notification back to the running process
func WriteSignalFile(oldID, newID string) error {
  os.MkdirAll(progressDir(), 0755)

  data, err := json.Marshal(map[string]string{"notifID": newID})
  if err != nil {
    return err
  }

  return os.WriteFile(filepath.Join(progressDir(), oldID+".signal"), data, 0644)
}

// CheckSignalFile returns the restored notification id and consumes the signal
func CheckSignalFile(id string) string {
  data, err := os.ReadFile(filepath.Join(progressDir(), id+".signal"))
  if err != nil {
    return ""
  }

  var signal map[string]string
  if err := json.Unmarshal(data, &signal); err != nil {
    return ""
  }

  os.Remove(filepath.Join(progressDir(), id+".signal"))
  return strings.TrimSpace(signal["notifID"])
}

// ClearSignalFile removes a pending signal without consuming it
func ClearSignalFile(id string) {
  os.Remove(filepath.Join(progressDir(), id+".signal"))
}

// SignalWaybar tells waybar to refresh the progress indicator
func SignalWaybar() {
  process.SendSignal("RTMIN+11", "waybar")
}

// RestoreAll recreates dismissed progress notifications and hands the new ids
// back to their running processes via signal files
func RestoreAll() error {
  files, err := filepath.Glob(filepath.Join(progressDir(), "*.state"))
  if err != nil {
    return err
  }

  var states []State
  for _, file := range files {
    data, err := os.ReadFile(file)
    if err != nil {
      continue
    }

    var state State
    if err := json.Unmarshal(data, &state); err != nil {
      continue
    }
    states = append(states, state)
  }

  // Restore in start order (ascending id) so later-started operations keep
  // higher ids and the waybar indicator keeps reflecting the latest one
  sort.Slice(states, func(i, j int) bool {
    a, _ := strconv.Atoi(states[i].NotifID)
    b, _ := strconv.Atoi(states[j].NotifID)
    return a < b
  })

  for _, state := range states {
    newID, err := sendProgress("", state.Glyph, state.Icon, state.Title, state.Percent)
    if err != nil {
      continue
    }

    WriteSignalFile(state.NotifID, newID)
    ClearState(state.NotifID)
  }

  SignalWaybar()
  return nil
}
