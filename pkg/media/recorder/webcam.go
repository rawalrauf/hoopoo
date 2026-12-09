// Webcam overlay management using Qt

package recorder

import (
  "fmt"

  "hoopoo/pkg/hardware"
  "hoopoo/pkg/system/process"
)

// StartWebcamOverlay starts Qt webcam overlay window
func StartWebcamOverlay(devicePath string) error {
  // Stop any existing overlay
  StopWebcamOverlay()

  // Auto-detect device if not specified
  if devicePath == "" {
    var err error
    devicePath, err = hardware.GetFirstWebcam()
    if err != nil {
      return fmt.Errorf("no webcam devices found")
    }
  }

  // Start Qt webcam overlay (handles sizing, positioning, aspect ratio automatically)
  args := []string{
    "qt", "webcam", "start",
    "--device", devicePath,
  }

  return process.Start("hoopoo", args...)
}

// StopWebcamOverlay kills the webcam overlay process
func StopWebcamOverlay() {
  process.KillForceByPattern("hoopoo qt webcam")
}

// IsWebcamOverlayRunning checks if webcam overlay is active
func IsWebcamOverlayRunning() bool {
  return process.IsRunningByPattern("hoopoo qt webcam")
}
