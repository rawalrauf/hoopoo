// Niri window management

package niri

import (
  "encoding/json"
  "os/exec"
  "strconv"
)

// GetWindows returns all open windows
func GetWindows() ([]Window, error) {
  out, err := exec.Command("niri", "msg", "-j", "windows").Output()
  if err != nil {
    return nil, err
  }

  var windows []Window
  if err := json.Unmarshal(out, &windows); err != nil {
    return nil, err
  }

  return windows, nil
}

// GetFocusedWindow returns the currently focused window
func GetFocusedWindow() (*Window, error) {
  out, err := exec.Command("niri", "msg", "--json", "focused-window").Output()
  if err != nil {
    return nil, err
  }

  var window Window
  if err := json.Unmarshal(out, &window); err != nil {
    return nil, err
  }

  return &window, nil
}

// CloseWindow closes a window by ID
func CloseWindow(id int) error {
  return exec.Command("niri", "msg", "action", "close-window", "--id", strconv.Itoa(id)).Run()
}

// FocusWindow focuses a window by ID
func FocusWindow(id int) error {
  return exec.Command("niri", "msg", "action", "focus-window", "--id", strconv.Itoa(id)).Run()
}

// FloatWindow floats a window by ID
func FloatWindow(id int) error {
  return exec.Command("niri", "msg", "action", "toggle-window-floating", "--id", strconv.Itoa(id)).Run()
}

// SetWindowSize sets window width and height by ID
func SetWindowSize(id, width, height int) error {
  widthStr := strconv.Itoa(width)
  heightStr := strconv.Itoa(height)
  
  // Set width
  if err := exec.Command("niri", "msg", "action", "set-window-width", "--id", strconv.Itoa(id), widthStr).Run(); err != nil {
    return err
  }
  
  // Set height
  return exec.Command("niri", "msg", "action", "set-window-height", "--id", strconv.Itoa(id), heightStr).Run()
}

// MoveFloatingWindow moves a floating window to an absolute position
func MoveFloatingWindow(id, x, y int) error {
  return exec.Command("niri", "msg", "action", "move-floating-window",
    "--id", strconv.Itoa(id),
    "--x", strconv.Itoa(x),
    "--y", strconv.Itoa(y)).Run()
}

// DoScreenTransition triggers a screen transition animation
func DoScreenTransition(delayMs int) error {
  return exec.Command("niri", "msg", "action", "do-screen-transition",
    "--delay-ms", strconv.Itoa(delayMs)).Run()
}
