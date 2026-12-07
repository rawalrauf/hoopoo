// Stateful handler: positions new floating windows with dimension-based filtering

package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"strings"
	"sync"

	"hoopoo/pkg/niri"
	"hoopoo/pkg/toggle"
)

// FloatingWindowHandler automatically positions new floating windows
type FloatingWindowHandler struct {
	seenWindows      map[int]bool
	mu               sync.Mutex
	debug            bool
	screenWidth      int
	screenHeight     int
	screenCached     bool
	screenCacheMutex sync.RWMutex
}

func NewFloatingWindowHandler() *FloatingWindowHandler {
	return &FloatingWindowHandler{}
}

// matchesPattern checks if app-id matches a pattern (supports * wildcard)
func matchesPattern(appID, pattern string) bool {
	// No wildcard - exact match
	if !strings.Contains(pattern, "*") {
		return appID == pattern
	}

	// Wildcard patterns
	if strings.HasSuffix(pattern, "*") {
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(appID, prefix)
	}

	if strings.HasPrefix(pattern, "*") {
		suffix := strings.TrimPrefix(pattern, "*")
		return strings.HasSuffix(appID, suffix)
	}

	// Middle wildcard: "prefix*suffix"
	if idx := strings.Index(pattern, "*"); idx > 0 {
		prefix := pattern[:idx]
		suffix := pattern[idx+1:]
		return strings.HasPrefix(appID, prefix) && strings.HasSuffix(appID, suffix)
	}

	return false
}

// Configuration constants
const (
	// Dimension threshold - windows smaller than this stay centered
	minWindowWidth  = 500
	minWindowHeight = 500

	// Margin per side (prevents overflow)
	safeMargin = 35 // 35px per side = 70px total per axis
)

// Ignore list - apps that stay centered (supports wildcards: * matches any characters)
var ignoreList = []string{
	"org.hoopoo.*",
	"hoopoo-qt.*",
  "xdg-desktop-portal-gtk",
  "mpv",
  "udiskie",
  "org.localsend.localsend_app",
  "at.yrlf.wl_mirror",
	"polkit-gnome-authentication-agent-1",
}

func (h *FloatingWindowHandler) getScreenDimensions() (int, int) {
	// Check cache first (read lock)
	h.screenCacheMutex.RLock()
	if h.screenCached {
		w, he := h.screenWidth, h.screenHeight
		h.screenCacheMutex.RUnlock()
		return w, he
	}
	h.screenCacheMutex.RUnlock()

	// Cache miss - query Niri (write lock)
	h.screenCacheMutex.Lock()
	defer h.screenCacheMutex.Unlock()

	// Double-check after acquiring write lock
	if h.screenCached {
		return h.screenWidth, h.screenHeight
	}

	// Get focused output info from Niri
	output, err := niri.GetFocusedOutputInfo()
	if err != nil {
		h.log("Failed to get screen dimensions, using fallback 1920×1080")
		h.screenWidth = 1920
		h.screenHeight = 1080
		h.screenCached = true
		return h.screenWidth, h.screenHeight
	}

	// Use logical dimensions (accounts for scaling)
	h.screenWidth = output.Logical.Width
	h.screenHeight = output.Logical.Height
	h.screenCached = true
	h.log("Cached screen dimensions: %dx%d (logical, scale: %.2f)", h.screenWidth, h.screenHeight, output.Logical.Scale)

	return h.screenWidth, h.screenHeight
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

	// Extract window dimensions from layout (use tile_size, not window_size)
	layoutData, ok := window["layout"].(map[string]interface{})
	if !ok {
		h.log("No layout data")
		return
	}

	tileSizeData, ok := layoutData["tile_size"].([]interface{})
	if !ok || len(tileSizeData) < 2 {
		h.log("No tile_size data")
		return
	}

	width := int(tileSizeData[0].(float64))
	height := int(tileSizeData[1].(float64))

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

	// Skip if in ignore list (supports wildcards)
	for _, pattern := range ignoreList {
		if matchesPattern(appID, pattern) {
			h.log("App matches ignore pattern %s, skipping", pattern)
			return
		}
	}

	// Skip if dimensions are small (likely dialog/overlay/popup)
	if width < minWindowWidth || height < minWindowHeight {
		h.log("Small window (%dx%d < %dx%d), skipping", width, height, minWindowWidth, minWindowHeight)
		return
	}

	// Count windows on current workspace - skip if this is the only window
	workspaceIDVal, _ := window["workspace_id"].(float64)
	currentWorkspaceID := int(workspaceIDVal)
	windowsOnWorkspace := 0

	// Query all windows and count those on same workspace
	out, err := exec.Command("niri", "msg", "--json", "windows").Output()
	if err == nil {
		var allWindows []map[string]interface{}
		if err := json.Unmarshal(out, &allWindows); err == nil {
			for _, w := range allWindows {
				if wsID, ok := w["workspace_id"].(float64); ok && int(wsID) == currentWorkspaceID {
					windowsOnWorkspace++
				}
			}
		}
	}

	// Skip if this is the only window on workspace (keep centered)
	if windowsOnWorkspace <= 1 {
		h.log("First/only window on workspace, skipping")
		return
	}

	h.log("Positioning window %d...", windowID)

	// Get cached screen dimensions
	screenWidth, screenHeight := h.getScreenDimensions()

	// Calculate safe positioning bounds (prevent overflow)
	margin := safeMargin

	// Calculate available space (screen minus margins on both sides)
	availableWidth := screenWidth - (margin * 2)
	availableHeight := screenHeight - (margin * 2)

	// Check which axes can move
	canMoveX := width <= availableWidth
	canMoveY := height <= availableHeight

	// Skip completely if window is too large in BOTH dimensions
	if !canMoveX && !canMoveY {
		h.log("Window too large (%dx%d) for available space (%dx%d), skipping positioning",
			width, height, availableWidth, availableHeight)
		return
	}

	h.log("Can move: X=%v, Y=%v (window: %dx%d, available: %dx%d)",
		canMoveX, canMoveY, width, height, availableWidth, availableHeight)

	// Only position on axes that have room
	if canMoveX {
		maxMoveX := availableWidth - width
		safeX := margin
		if maxMoveX > 0 {
			safeX = margin + rand.Intn(maxMoveX+1)
		}

		h.log("Moving X to %dpx (maxMove: %d)", safeX, maxMoveX)
		exec.Command("niri", "msg", "action", "move-floating-window",
			"--id", fmt.Sprint(windowID),
			"--x", fmt.Sprint(safeX)).Run()
	}

	if canMoveY {
		maxMoveY := availableHeight - height
		safeY := margin
		if maxMoveY > 0 {
			safeY = margin + rand.Intn(maxMoveY+1)
		}

		h.log("Moving Y to %dpx (maxMove: %d)", safeY, maxMoveY)
		exec.Command("niri", "msg", "action", "move-floating-window",
			"--id", fmt.Sprint(windowID),
			"--y", fmt.Sprint(safeY)).Run()
	}

	h.log("✅ Window %d positioned (X: %v, Y: %v)", windowID, canMoveX, canMoveY)
}
