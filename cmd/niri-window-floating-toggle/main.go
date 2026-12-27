// hoopoo:summary=Toggle between scrolling and floating window layouts.

package cmd_niri_window_floating_toggle

import (
	"fmt"
	"math"
	"math/rand"
	"os/exec"
	"syscall"
	"time"

	"hoopoo/pkg/niri"
	"hoopoo/pkg/system/pattern"
	"hoopoo/pkg/toggle"
)

const toggleFile = "window-floating-enabled.kdl"
const transparencyToggleFile = "transparency-disabled.kdl"
const safeMargin = 35 // pixels per side

const kdlContent = `prefer-no-csd false
window-rule {
    open-floating true
}
`

// Ignore list - apps that should never be toggled (stay in their current state)
var ignoreRules = []pattern.Rule{
	{AppID: `r^org\.hoopoo\.[^.]+$`},  // org.hoopoo.X (single segment, excludes .tile apps)
	{AppID: "hoopoo-qt.*"},
	{AppID: "xdg-desktop-portal-gtk"},
	{AppID: "polkit-gnome-authentication-agent-1"},
	{AppID: "org.gnome.Calculator"},
	{AppID: "org.localsend.localsend_app"},
	{AppID: "udiskie"},
	{AppID: "mpv"},
	{AppID: "at.yrlf.wl_mirror"},
	{Title: `r(?i)^picture.?in.?picture$`},
}

// positionWindow randomly positions a floating window with safe margins
func positionWindow(windowID, width, height, screenWidth, screenHeight int) {
	// Calculate available space (screen minus margins on both sides)
	availableWidth := screenWidth - (safeMargin * 2)
	availableHeight := screenHeight - (safeMargin * 2)

	// Check which axes can move
	canMoveX := width <= availableWidth
	canMoveY := height <= availableHeight

	// Position on X axis
	if canMoveX {
		maxMoveX := availableWidth - width
		safeX := safeMargin
		if maxMoveX > 0 {
			safeX = safeMargin + rand.Intn(maxMoveX+1)
		}
		exec.Command("niri", "msg", "action", "move-floating-window",
			"--id", fmt.Sprint(windowID),
			"--x", fmt.Sprint(safeX)).Run()
	}

	// Position on Y axis
	if canMoveY {
		maxMoveY := availableHeight - height
		safeY := safeMargin
		if maxMoveY > 0 {
			safeY = safeMargin + rand.Intn(maxMoveY+1)
		}
		exec.Command("niri", "msg", "action", "move-floating-window",
			"--id", fmt.Sprint(windowID),
			"--y", fmt.Sprint(safeY)).Run()
	}
}


func Run(argv []string) {
	// Trigger smooth screen transition at the start
	niri.DoScreenTransition(250)

	// Check if currently enabled
	isEnabled := exec.Command("hoopoo", "niri", "toggle", "enabled", toggleFile).Run() == nil

	if isEnabled {
		// Toggling OFF (floating → scrolling)
		windows, err := niri.GetWindows()
		if err != nil {
			return
		}

		for _, w := range windows {
			// Skip windows in ignore rules (system apps, presentation terminals, PiP, etc.)
			if pattern.MatchAny(w.AppID, w.Title, ignoreRules) {
				continue
			}

			// Only toggle floating windows (tile them)
			if w.IsFloating {
				if w.Layout.WindowSize[0] <= 0 || w.Layout.WindowSize[1] <= 0 {
					continue
				}
				niri.FloatWindow(w.ID)
			}
		}

		time.Sleep(25 * time.Millisecond)

		updatedWindows, err := niri.GetWindows()
		if err != nil {
			exec.Command("hoopoo", "niri", "toggle", "clear", toggleFile).Run()
			exec.Command("hoopoo", "notification", "send", "-g", "󰕬", "Scrolling layout enabled").Run()
			return
		}

		for _, w := range windows {
			if !w.IsFloating {
				continue
			}

			for _, uw := range updatedWindows {
				if uw.ID == w.ID && !uw.IsFloating {
					tiledHeight := uw.Layout.WindowSize[1]
					if tiledHeight <= 0 {
						continue
					}

					// Use high-precision float64 throughout
					floatWidth := float64(w.Layout.WindowSize[0])
					floatHeight := float64(w.Layout.WindowSize[1])
					aspectRatio := floatWidth / floatHeight

					// Calculate with full precision, truncate only at the end
					newWidthFloat := aspectRatio * float64(tiledHeight)
					newWidth := int(newWidthFloat)

					if newWidth > 0 && newWidth <= tiledHeight*3 {
						exec.Command("niri", "msg", "action", "set-window-width", "--id", fmt.Sprintf("%d", uw.ID), fmt.Sprintf("%d", newWidth)).Run()
					}
					break
				}
			}
		}

		exec.Command("hoopoo", "niri", "toggle", "clear", toggleFile).Run()
		exec.Command("hoopoo", "notification", "send", "-g", "󰕬", "Scrolling layout enabled").Run()
	} else {
		// Toggling ON (scrolling → floating)
		// Before enabling floating, ensure transparency is disabled, for performence issues
		transparencyDisabled := toggle.Enabled("niri/" + transparencyToggleFile)
		if !transparencyDisabled {
			// Call transparency toggle to disable it (creates opacity 1.0 rule)
			exec.Command("hoopoo", "niri", "window", "transparency", "toggle").Run()
		}

		// Get screen size for ratio calculation
		output, err := niri.GetFocusedOutputInfo()
		if err != nil {
			return
		}
		screenWidth := output.Logical.Width
		screenHeight := output.Logical.Height

		// Define size ratio threshold (e.g., 70% of screen)
		const sizeRatio = 0.7
		maxWidth := int(float64(screenWidth) * sizeRatio)
		maxHeight := int(float64(screenHeight) * sizeRatio)

		// Get already running window list
		windows, err := niri.GetWindows()
		if err != nil {
			return
		}

		// Float each window and resize if too large (only if coming from scrolling mode)
		for _, w := range windows {
			// Skip windows in ignore rules (system apps, presentation terminals, PiP, etc.)
			if pattern.MatchAny(w.AppID, w.Title, ignoreRules) {
				continue
			}

			// Validate dimensions
			windowWidth := w.Layout.WindowSize[0]
			windowHeight := w.Layout.WindowSize[1]

			if windowWidth <= 0 || windowHeight <= 0 {
				continue
			}

			// Float the window (only toggles tiled windows, skips already floating)
			if !w.IsFloating {
				niri.FloatWindow(w.ID)
			}

			// Only resize if window was NOT already floating (i.e., it's coming from scrolling mode)
			// If window was already floating, skip resize to avoid shrinking on each toggle
			if !w.IsFloating && (windowWidth > maxWidth || windowHeight > maxHeight) {
				// Calculate scale factor to fit within 70% bounds while preserving aspect ratio
				scaleW := float64(maxWidth) / float64(windowWidth)
				scaleH := float64(maxHeight) / float64(windowHeight)
				scale := math.Min(scaleW, scaleH) // Use smaller scale to fit both dimensions

				// Use math.Round for proper rounding instead of truncation
				newWidth := int(math.Round(float64(windowWidth) * scale))
				newHeight := int(math.Round(float64(windowHeight) * scale))

				// Safety check: dimensions should be reasonable
				if newWidth > 0 && newHeight > 0 && newWidth <= screenWidth && newHeight <= screenHeight {
					niri.SetWindowSize(w.ID, newWidth, newHeight)

					// Position the window after resizing
					positionWindow(w.ID, newWidth, newHeight, screenWidth, screenHeight)
				}
			}
		}

		// Now create floating toggle file
		niri.WriteState(toggleFile, kdlContent)
		exec.Command("hoopoo", "notification", "send", "-g", "󱂬", "Floating layout enabled").Run()
	}

	// Restart niri
	cmd := exec.Command("hoopoo", "restart", "niri")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Run()
}
