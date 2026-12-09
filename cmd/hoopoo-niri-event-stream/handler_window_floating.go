// Stateful handler: resizes and randomly positions new floating windows.

package main

import (
	"math"
	"math/rand"

	"hoopoo/pkg/niri"
	"hoopoo/pkg/system/pattern"
	"hoopoo/pkg/toggle"
)

type FloatingWindowHandler struct {
	seenWindows      map[int]bool
	screenWidth      int
	screenHeight     int
	screenCacheValid bool
}

func NewFloatingWindowHandler() *FloatingWindowHandler {
	return &FloatingWindowHandler{
		seenWindows: make(map[int]bool),
	}
}

const (
	minWindowWidth  = 300
	minWindowHeight = 300
	safeMargin      = 5
	topBarReserve   = 38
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
	// Invalidate screen cache on monitor/scale changes
	if _, ok := event["OutputsChanged"]; ok {
		h.screenCacheValid = false
		return
	}
	if _, ok := event["WindowLayoutsChanged"]; ok {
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

	// Wait for window to be floated by niri window rules
	if !w.IsFloating {
		return
	}

	// Skip ignored apps and tiny windows
	if pattern.MatchAny(w.AppID, w.Title, ignoreRules) {
		h.seenWindows[w.ID] = true
		return
	}
	if width < minWindowWidth || height < minWindowHeight {
		h.seenWindows[w.ID] = true
		return
	}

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

	availableWidth := h.screenWidth - (safeMargin * 2)
	availableHeight := (h.screenHeight - topBarReserve) - (safeMargin * 2)
	if availableWidth <= 0 || availableHeight <= 0 {
		return
	}

	// Resize if needed
	finalWidth, finalHeight := fitWithin(width, height, availableWidth, availableHeight)
	if finalWidth != width || finalHeight != height {
		if err := niri.SetWindowSize(w.ID, finalWidth, finalHeight); err != nil {
			return
		}
	}

	h.seenWindows[w.ID] = true

	// If this is the only floating window on the focused workspace, keep it centered (don't move)
	// But we still resize it above, so single windows fit properly
	focusedWorkspaceID := h.getFocusedWorkspaceID()
	if focusedWorkspaceID > 0 && w.WorkspaceID == focusedWorkspaceID {
		floatingCount := h.countFloatingWindowsOnWorkspace(w.WorkspaceID)
		if floatingCount <= 1 {
			return
		}
	}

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
	if maxX > 0 {
		x += rand.Intn(maxX + 1)
	}
	if maxY > 0 {
		y += rand.Intn(maxY + 1)
	}
	niri.MoveFloatingWindow(w.ID, x, y)
	
	// Add smooth animation transition immediately after movement
	niri.DoScreenTransition(50)
}

func (h *FloatingWindowHandler) getFocusedWorkspaceID() int {
	windows, err := niri.GetWindows()
	if err != nil {
		return 0
	}
	for _, w := range windows {
		if w.IsFocused {
			return w.WorkspaceID
		}
	}
	return 0
}

func (h *FloatingWindowHandler) countFloatingWindowsOnWorkspace(workspaceID int) int {
	windows, err := niri.GetWindows()
	if err != nil {
		return 0
	}
	count := 0
	for _, w := range windows {
		if w.WorkspaceID == workspaceID && w.IsFloating {
			count++
		}
	}
	return count
}

func (h *FloatingWindowHandler) handleWindowClosed(eventData interface{}) {
	w, ok := h.parseWindow(eventData)
	if !ok {
		return
	}

	delete(h.seenWindows, w.ID)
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
