// Stateful handler: resizes and randomly positions new floating windows.

package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"time"

	"hoopoo/pkg/niri"
	"hoopoo/pkg/system/pattern"
	"hoopoo/pkg/toggle"
)

type FloatingWindowHandler struct {
	seenWindows      map[int]bool
	workspaceCounts  map[int]int
	screenWidth      int
	screenHeight     int
	screenCacheValid bool
	debug            bool
}

func NewFloatingWindowHandler() *FloatingWindowHandler {
	return &FloatingWindowHandler{
		seenWindows:     make(map[int]bool),
		workspaceCounts: make(map[int]int),
		debug:           os.Getenv("HOOPOO_FLOAT_DEBUG") != "",
	}
}

func (h *FloatingWindowHandler) log(format string, args ...interface{}) {
	if h.debug {
		fmt.Fprintf(os.Stderr, "[FloatHandler] "+format+"\n", args...)
	}
}

const (
	minWindowWidth  = 300
	minWindowHeight = 300
	safeMargin      = 15  // Visual margin from screen edges
)

var ignoreRules = []pattern.Rule{
	{AppID: `r^org\.hoopoo\.[^.]+$`},
	{AppID: "hoopoo-qt.*"},
	{AppID: "xdg-desktop-portal-gtk"},
	{AppID: "mpv"},
	{AppID: "udiskie"},
	{AppID: "org.localsend.localsend_app"},
	{AppID: "at.yrlf.wl_mirror"},
	{AppID: "polkit-gnome-authentication-agent-1"},
	{AppID: "org.gnome.Calculator"},
	{Title: `r(?i)^picture.?in.?picture$`},
}

func (h *FloatingWindowHandler) Handle(event map[string]interface{}, stream <-chan map[string]interface{}) {
	// Invalidate screen cache on monitor changes
	if _, ok := event["OutputsChanged"]; ok {
		h.screenCacheValid = false
		return
	}

	// Handle window close events
	if eventData, ok := event["WindowClosed"]; ok {
		h.handleWindowClosed(eventData)
		return
	}

	// Only handle window opened/changed events
	eventData, ok := event["WindowOpenedOrChanged"]
	if !ok {
		return
	}

	// Early exit if floating mode disabled
	if !toggle.Enabled("niri/window-floating-enabled.kdl") {
		return
	}

	w, ok := h.parseWindow(eventData)
	if !ok {
		return
	}

	// Skip if already processed
	if h.seenWindows[w.ID] {
		return
	}

	width := int(w.Layout.WindowSize[0])
	height := int(w.Layout.WindowSize[1])

	h.log("Window %d (%s) %dx%d floating=%v", w.ID, w.AppID, width, height, w.IsFloating)

	// Wait for window to be floated by niri window rules
	if !w.IsFloating {
		h.log("  Not floating yet, waiting")
		return
	}

	// Skip ignored apps and tiny windows
	if pattern.MatchAny(w.AppID, w.Title, ignoreRules) {
		h.log("  Ignored (matches rule)")
		h.seenWindows[w.ID] = true
		return
	}
	if width < minWindowWidth || height < minWindowHeight {
		h.log("  Ignored (too small)")
		h.seenWindows[w.ID] = true
		return
	}

	h.log("  Processing...")

	// Get screen dimensions (cached)
	if !h.screenCacheValid {
		output, err := niri.GetFocusedOutputInfo()
		if err != nil {
			return
		}
		h.screenWidth = output.Logical.Width
		h.screenHeight = output.Logical.Height
		h.screenCacheValid = true
	}

	// Apply small visual margin on all sides
	// Note: Niri adds decorations (waybar 37px + window title bar ~37px)
	// When we position at Y=15, niri places at Y=52 (adds title bar offset)
	// Available height = screen - waybar - title bar - margins
	niriTitleBar := 37
	availableWidth := h.screenWidth - (safeMargin * 2)
	availableHeight := h.screenHeight - 37 - niriTitleBar - (safeMargin * 2)
	h.log("  Available: %dx%d (screen=%dx%d, margin=%d)", availableWidth, availableHeight, h.screenWidth, h.screenHeight, safeMargin)
	if availableWidth <= 0 || availableHeight <= 0 {
		return
	}

	// Resize if needed
	finalWidth, finalHeight := fitWithin(width, height, availableWidth, availableHeight)
	if finalWidth != width || finalHeight != height {
		h.log("  Resizing: %dx%d -> %dx%d", width, height, finalWidth, finalHeight)
		if err := niri.SetWindowSize(w.ID, finalWidth, finalHeight); err != nil {
			h.log("  Resize failed: %v", err)
			return
		}
		// Wait for niri's resize and centering animations to complete
		time.Sleep(200 * time.Millisecond)
	} else {
		h.log("  No resize needed")
	}

	h.seenWindows[w.ID] = true
	h.workspaceCounts[w.WorkspaceID]++

	// Position all windows (including first) to ensure no overflow
	// Position randomly within safe bounds
	maxX := availableWidth - finalWidth
	maxY := availableHeight - finalHeight
	if maxX < 0 {
		maxX = 0
	}
	if maxY < 0 {
		maxY = 0
	}

	x := safeMargin
	y := safeMargin
	// Randomize position for 2nd+ windows
	if h.workspaceCounts[w.WorkspaceID] > 1 {
		if maxX > 0 {
			x += rand.Intn(maxX + 1)
		}
		if maxY > 0 {
			y += rand.Intn(maxY + 1)
		}
	}
	h.log("  Positioning at (%d,%d)", x, y)
	niri.MoveFloatingWindow(w.ID, x, y)
}

func (h *FloatingWindowHandler) handleWindowClosed(eventData interface{}) {
	w, ok := h.parseWindow(eventData)
	if !ok {
		return
	}

	delete(h.seenWindows, w.ID)
	if w.WorkspaceID > 0 && h.workspaceCounts[w.WorkspaceID] > 0 {
		h.workspaceCounts[w.WorkspaceID]--
	}
}

type eventWindow struct {
	ID          int    `json:"id"`
	AppID       string `json:"app_id"`
	Title       string `json:"title"`
	WorkspaceID int    `json:"workspace_id"`
	IsFloating  bool   `json:"is_floating"`
	Layout      struct {
		WindowSize [2]float64 `json:"window_size"`
	} `json:"layout"`
}

func (h *FloatingWindowHandler) parseWindow(eventData interface{}) (eventWindow, bool) {
	eventMap, ok := eventData.(map[string]interface{})
	if !ok {
		return eventWindow{}, false
	}
	rawWindow, ok := eventMap["window"].(map[string]interface{})
	if !ok {
		return eventWindow{}, false
	}

	var w eventWindow
	w.ID = int(rawWindow["id"].(float64))
	w.AppID, _ = rawWindow["app_id"].(string)
	w.Title, _ = rawWindow["title"].(string)
	if wsID, ok := rawWindow["workspace_id"].(float64); ok {
		w.WorkspaceID = int(wsID)
	}
	w.IsFloating, _ = rawWindow["is_floating"].(bool)

	if layout, ok := rawWindow["layout"].(map[string]interface{}); ok {
		if size, ok := layout["window_size"].([]interface{}); ok && len(size) == 2 {
			w.Layout.WindowSize[0], _ = size[0].(float64)
			w.Layout.WindowSize[1], _ = size[1].(float64)
		}
	}

	return w, w.ID > 0
}

func fitWithin(width, height, maxWidth, maxHeight int) (int, int) {
	if width <= maxWidth && height <= maxHeight {
		return width, height
	}
	scale := math.Min(float64(maxWidth)/float64(width), float64(maxHeight)/float64(height))
	return int(math.Round(float64(width) * scale)), int(math.Round(float64(height) * scale))
}
