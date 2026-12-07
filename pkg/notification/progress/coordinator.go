// Progress coordinator - high-level API for progress notifications

package progress

import (
  "os/exec"
  "strings"

  "hoopoo/pkg/notification"
)

// StartProgress creates the initial progress notification and returns its id
func StartProgress(glyph, icon, title string) (string, error) {
  return notification.SendWithID(notification.Options{
    Glyph:    displayGlyph(glyph, icon),
    Icon:     icon,
    Headline: title,
    Timeout:  timeoutFor(0),
  })
}

// SendProgressUpdate updates a running progress notification and returns the id
// to use on the next call.
//
// While the notification is visible it is updated in place (same id). If the
// user dismissed it, the update is not resurrected; instead the operation is
// recorded for waybar. A signal file written by a waybar restore is consumed so
// the running process follows the restored notification.
func SendProgressUpdate(id, glyph, icon, title string, percent int) (string, error) {
  if restored := CheckSignalFile(id); restored != "" {
    id = restored
  }

  if percent >= 100 {
    if active(id) {
      sendProgress(id, glyph, icon, title, percent)
    }
    ClearState(id)
    ClearSignalFile(id)
    SignalWaybar()
    return id, nil
  }

  if !active(id) {
    SaveState(id, percent, title, glyph, icon)
    SignalWaybar()
    return id, nil
  }

  _, err := sendProgress(id, glyph, icon, title, percent)
  if err != nil {
    return id, err
  }
  ClearState(id)
  return id, nil
}

// CompleteProgress shows completion and clears any waybar state
func CompleteProgress(id, glyph, icon, title string) error {
  _, err := SendProgressUpdate(id, glyph, icon, title, 100)
  return err
}

// sendProgress creates or updates a single progress notification in place
func sendProgress(id, glyph, icon, title string, percent int) (string, error) {
  return notification.SendWithID(notification.Options{
    Glyph:       displayGlyph(glyph, icon),
    Icon:        icon,
    Headline:    title,
    Description: Format(percent),
    ReplaceID:   id,
    Timeout:     timeoutFor(percent),
  })
}

// displayGlyph decides whether the glyph also belongs in the notification text.
// The glyph always represents the waybar indicator icon for progress operations.
// When an image icon (-i) is supplied, the glyph is reserved for waybar only and
// the notification shows just the image. Otherwise the glyph is rendered in both
// the notification and waybar.
func displayGlyph(glyph, icon string) string {
  if icon != "" {
    return ""
  }
  return glyph
}

func timeoutFor(percent int) int {
  if percent >= 100 {
    return 15000
  }
  return 300000
}

// active reports whether the notification is still shown (not dismissed)
func active(id string) bool {
  output, err := exec.Command("makoctl", "list").Output()
  if err != nil {
    return false
  }
  return strings.Contains(string(output), "Notification "+id+":")
}
