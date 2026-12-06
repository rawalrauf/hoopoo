// Stateful handler: positions new floating windows with dimension-based filtering

package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"sync"

	"hoopoo/pkg/toggle"
)

// FloatingWindowHandler automatically positions new floating windows
type FloatingWindowHandler struct {
	seenWindows map[int]bool
	mu          sync.Mutex
	debug       bool
	ignoreList  map[string]bool
}

func NewFloatingWindowHandler() *FloatingWindowHandler {
	return &FloatingWindowHandler{
		ignoreList: map[string]bool{
			// Add apps that need center positioning (kept at default)
			"hoopoo-qt.confirm":                       true,
			"hoopoo-qt.input":                         true,
			"hoopoo-webcam-overlay":                   true,
			"polkit-gnome-authentication-agent-1":     true,
			// Add more as needed
		},
	}
}

func (h *FloatingWindowHandler) log(format string, args ...interface{}) {
	if h.debug {
		fmt.Fprintf(os.Stderr, "[FloatingHandler] "+format+"\n", args...)
	}
}

func (h *FloatingWindowHandler) Handle(event map[string]interface{}, stream <-chan map[string]interface{}) {
	// Only process "WindowOpenedOrChanged" events
	eventData, ok := event["WindowOpenedOrChanged"]
	if !ok {
		return
	}

	h.log("WindowOpenedOrChanged event received")

	// Check if floating mode is enabled
	if !toggle.Enabled("niri/window-floating-enabled.kdl") {
		h.log("Floating mode disabled, skipping")
		return
	}

	h.log("Floating mode enabled")

	// Extract nested window object
	eventMap, ok := eventData.(map[string]interface{})
	if !ok {
		h.log("Failed to cast eventData to map")
		return
	}

	windowData, ok := eventMap["window"]
	if !ok {
		h.log("No window key in event")
		return
	}

	window, ok := windowData.(map[string]interface{})
	if !ok {
		h.log("Failed to cast window to map")
		return
	}

	// Extract window properties with nil checks
	idVal, ok := window["id"]
	if !ok || idVal == nil {
		h.log("Window ID is nil or missing")
		return
	}
	windowID := int(idVal.(float64))

	appID, _ := window["app_id"].(string)
	isFloating, _ := window["is_floating"].(bool)

	// Extract window dimensions from layout
	layoutData, ok := window["layout"].(map[string]interface{})
	if !ok {
		h.log("No layout data")
		return
	}

	windowSizeData, ok := layoutData["window_size"].([]interface{})
	if !ok || len(windowSizeData) < 2 {
		h.log("No window_size data")
		return
	}

	width := int(windowSizeData[0].(float64))
	height := int(windowSizeData[1].(float64))

	h.log("Window %d (%s), size: %dx%d, floating=%v", windowID, appID, width, height, isFloating)

	// Initialize seen windows map
	h.mu.Lock()
	if h.seenWindows == nil {
		h.seenWindows = make(map[int]bool)
	}

	// Skip if already processed
	if h.seenWindows[windowID] {
		h.mu.Unlock()
		h.log("Window %d already seen, skipping", windowID)
		return
	}

	// Mark as seen
	h.seenWindows[windowID] = true
	h.mu.Unlock()

	h.log("New window detected")

	// Skip if not floating yet (Niri rule will float it)
	if !isFloating {
		h.log("Window not floating yet, skipping")
		return
	}

	// Skip if in ignore list (apps that need center positioning)
	if h.ignoreList[appID] {
		h.log("App in ignore list, skipping")
		return
	}

	// Skip if dimensions are small (likely dialog/overlay/popup)
	// Threshold: 480×420 - dialogs max at 450×400, this gives small buffer
	if width < 480 || height < 420 {
		h.log("Small window (%dx%d < 480x420), skipping", width, height)
		return
	}

	h.log("Positioning window %d...", windowID)

	// Position randomly with safe bounds
	// X: 5-45% (wider horizontal spread)
	// Y: 5-30% (less vertical movement)
	x := rand.Intn(41) + 5  // 5-45%
	y := rand.Intn(26) + 5  // 5-30%

	h.log("Moving to %d%% x %d%% y", x, y)

	exec.Command("niri", "msg", "action", "move-floating-window",
		"--id", fmt.Sprint(windowID),
		"--x", fmt.Sprintf("%d%%", x),
		"--y", fmt.Sprintf("%d%%", y)).Run()

	h.log("✅ Window %d positioned", windowID)
}

func (h *FloatingWindowHandler) countWindowsOnWorkspace(workspaceID int) int {
	// No longer needed - kept for compatibility
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.seenWindows)
}
