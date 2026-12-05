// Webcam overlay management using mpv

package recorder

import (
  "fmt"

  "hoopoo/pkg/hardware"
  "hoopoo/pkg/niri"
  "hoopoo/pkg/system/process"
)

// StartWebcamOverlay starts mpv webcam overlay window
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

  // Get screen dimensions for scale-aware sizing
  output, err := niri.GetFocusedOutputInfo()
  if err != nil {
    return err
  }

  // Detect camera's native resolution to get aspect ratio
  resolutions, err := hardware.GetWebcamResolutions(devicePath)
  var cameraWidth, cameraHeight int

  if err == nil && len(resolutions) > 0 {
    // Use first available resolution (usually the native one)
    fmt.Sscanf(resolutions[0], "%dx%d", &cameraWidth, &cameraHeight)
  }

  // Fallback to common aspect ratios if detection fails
  if cameraWidth == 0 || cameraHeight == 0 {
    cameraWidth = 16
    cameraHeight = 9  // Default to 16:9
  }

  // Calculate overlay size maintaining camera's native aspect ratio
  physicalHeight := output.Modes[output.CurrentMode].Height
  scale := output.Logical.Scale
  baseHeight := physicalHeight * 24 / 100
  overlayHeight := int(float64(baseHeight) * scale)
  overlayWidth := overlayHeight * cameraWidth / cameraHeight  // Use camera's aspect ratio

  args := []string{
    "av://v4l2:" + devicePath,
    "--profile=low-latency",
    "--vf=hflip",
    "--title=WebcamOverlay",
    "--wayland-app-id=hoopoo-webcam-overlay",  // Custom app ID for window rules
    fmt.Sprintf("--geometry=%dx%d", overlayWidth, overlayHeight),
    "--no-osc",                      // No on-screen controller
    "--no-osd-bar",                  // No on-screen display bar
    "--no-input-default-bindings",   // Disable all default keybindings
    "--input-conf=/dev/null",        // No input config file
    "--msg-level=all=no",
  }

  return process.Start("mpv", args...)
}

// StopWebcamOverlay kills the webcam overlay process
func StopWebcamOverlay() {
  process.KillByName("WebcamOverlay")
}

// IsWebcamOverlayRunning checks if webcam overlay is active
func IsWebcamOverlayRunning() bool {
  return process.IsRunningByName("WebcamOverlay")
}
