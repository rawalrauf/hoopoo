// Stateful handler: resizes and randomly positions new floating windows within
// scale-aware safe bounds.

package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"sync"

	"hoopoo/pkg/niri"
	"hoopoo/pkg/system/pattern"
	"hoopoo/pkg/toggle"
)

// FloatingWindowHandler automatically resizes and positions new floating windows.
type FloatingWindowHandler struct {
	seenWindows map[int]bool
	mu          sync.Mutex
	debug       bool
}

func NewFloatingWindowHandler() *FloatingWindowHandler {
	return &FloatingWindowHandler{debug: os.Getenv("HOOPOO_EVENT_DEBUG") != ""}
}

// Configuration constants.
const (
	// Windows smaller than this are likely dialogs/overlays: leave them centered.
	minWindowWidth  = 300
	minWindowHeight = 300

	// Distance kept from each screen edge. Applied to logical dimensions, which
	// already account for display scale, so this is a fixed visual gap at any DPI.
	safeMargin = 35

	// Height reserved at the top for the bar (waybar exclusive zone). Floating
	// move-coordinates are measured from the work-area top (below the bar), so the
	// usable height is the output height minus this reserve. Waybar's height is in
	// logical pixels, so this stays constant across display scales (it does NOT
	// grow with DPI). Includes the bar's ~2px border/rounding on top of its 35px.
	topBarReserve = 38
)

// Windows that should never be moved (keep centered / system-managed).
var ignoreRules = []pattern.Rule{
	{AppID: `r^org\.hoopoo\.[^.]+$`}, // org.hoopoo.X (single segment, excludes .tile apps)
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

// eventWindow is the subset of a niri window we need. Sizes are float64 so the
// struct tolerates both integer and floating-point JSON values.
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

func (h *FloatingWindowHandler) log(format string, args ...interface{}) {
	if h.debug {
		fmt.Fprintf(os.Stderr, "[FloatingHandler] "+format+"\n", args...)
	}
}

func (h *FloatingWindowHandler) isSeen(id int) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.seenWindows != nil && h.seenWindows[id]
}

func (h *FloatingWindowHandler) markSeen(id int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.seenWindows == nil {
		h.seenWindows = make(map[int]bool)
	}
	h.seenWindows[id] = true
}

func parseWindow(raw map[string]interface{}) (eventWindow, bool) {
	b, err := json.Marshal(raw)
	if err != nil {
		return eventWindow{}, false
	}
	var w eventWindow
	if err := json.Unmarshal(b, &w); err != nil {
		return eventWindow{}, false
	}
	return w, true
}

func (h *FloatingWindowHandler) Handle(event map[string]interface{}, stream <-chan map[string]interface{}) {
	// 1. Only react to window opened/changed events.
	eventData, ok := event["WindowOpenedOrChanged"]
	if !ok {
		return
	}

	// 2. Do nothing unless floating mode is active.
	if !toggle.Enabled("niri/window-floating-enabled.kdl") {
		return
	}

	// 3. Extract and parse the window object.
	eventMap, ok := eventData.(map[string]interface{})
	if !ok {
		return
	}
	rawWindow, ok := eventMap["window"].(map[string]interface{})
	if !ok {
		return
	}
	w, ok := parseWindow(rawWindow)
	if !ok {
		return
	}

	width := int(w.Layout.WindowSize[0])
	height := int(w.Layout.WindowSize[1])

	// 4. Skip windows already handled. A window that is not floating yet is NOT
	// marked, so we can catch it on a later event once niri floats it.
	if h.isSeen(w.ID) {
		h.log("Window %d already seen, skipping", w.ID)
		return
	}

	h.log("Window %d (%s) %dx%d floating=%v", w.ID, w.AppID, width, height, w.IsFloating)

	// 5. Wait until niri's window-rule has floated the window.
	if !w.IsFloating {
		h.log("Window %d not floating yet, waiting", w.ID)
		return
	}
	h.log("Window %d is floating, proceeding", w.ID)

	// 6. Permanent skips: mark seen so they are never reconsidered.
	if pattern.MatchAny(w.AppID, w.Title, ignoreRules) {
		h.log("Window %d matches ignore rule, skipping permanently", w.ID)
		h.markSeen(w.ID)
		return
	}
	if width < minWindowWidth || height < minWindowHeight {
		h.log("Window %d too small (%dx%d), skipping permanently", w.ID, width, height)
		h.markSeen(w.ID)
		return
	}
	h.log("Window %d passed all filters, proceeding to resize/position", w.ID)

	// 7. Screen dimensions in logical pixels (already include display scale).
	screenWidth, screenHeight, ok := h.screenSize()
	if !ok {
		h.log("Failed to get screen size, returning")
		return
	}
	h.log("Screen size: %dx%d", screenWidth, screenHeight)

	// Usable area. X has no side reserve (bar is on top), so it is the full width
	// minus the margins. Y is the work area (output height minus the top bar)
	// minus the margins, because floating move-coordinates start below the bar.
	availableWidth := screenWidth - (safeMargin * 2)
	availableHeight := (screenHeight - topBarReserve) - (safeMargin * 2)
	h.log("Available area: %dx%d (topBarReserve=%d)", availableWidth, availableHeight, topBarReserve)
	if availableWidth <= 0 || availableHeight <= 0 {
		h.log("Invalid available area, returning")
		return
	}

	// 8. Resize first (so sizing animates from center before any move), then move.
	h.log("Checking resize: window=%dx%d available=%dx%d", width, height, availableWidth, availableHeight)
	finalWidth, finalHeight, resized := fitWithin(width, height, availableWidth, availableHeight)
	h.log("fitWithin result: final=%dx%d resized=%v", finalWidth, finalHeight, resized)
	if resized {
		h.log("Window %d resized: %dx%d -> %dx%d", w.ID, width, height, finalWidth, finalHeight)
		if err := niri.SetWindowSize(w.ID, finalWidth, finalHeight); err != nil {
			h.log("Failed to resize window %d: %v", w.ID, err)
		}
		// Update dimensions for positioning calculations
		width = finalWidth
		height = finalHeight
	}

	// Mark processed now that size is settled.
	h.markSeen(w.ID)

	// 9. Keep the first/only window on a workspace centered.
	wsCount := h.workspaceWindowCount(w.WorkspaceID)
	h.log("Workspace %d has %d windows", w.WorkspaceID, wsCount)
	if wsCount <= 1 {
		h.log("First/only window on workspace, keeping centered")
		return
	}

	// 10. Position randomly within the safe bounds using the final size.
	x := randomCoord(safeMargin, availableWidth-finalWidth)
	y := randomCoord(safeMargin, availableHeight-finalHeight)
	h.log("Window %d positioned at %d,%d", w.ID, x, y)
	if err := niri.MoveFloatingWindow(w.ID, x, y); err != nil {
		h.log("Failed to move window %d: %v", w.ID, err)
	}
}

// screenSize returns the focused output's logical dimensions.
func (h *FloatingWindowHandler) screenSize() (int, int, bool) {
	output, err := niri.GetFocusedOutputInfo()
	if err != nil {
		h.log("Failed to get output info: %v", err)
		return 0, 0, false
	}
	return output.Logical.Width, output.Logical.Height, true
}

// workspaceWindowCount counts windows on the given workspace.
func (h *FloatingWindowHandler) workspaceWindowCount(workspaceID int) int {
	windows, err := niri.GetWindows()
	if err != nil {
		return 0
	}
	count := 0
	for _, w := range windows {
		if w.WorkspaceID == workspaceID {
			count++
		}
	}
	return count
}

// fitWithin scales a size down (preserving aspect ratio) so it fits inside the
// given bounds. Returns the fitted size and whether any change was made.
func fitWithin(width, height, maxWidth, maxHeight int) (int, int, bool) {
	if width <= maxWidth && height <= maxHeight {
		return width, height, false
	}
	scale := math.Min(float64(maxWidth)/float64(width), float64(maxHeight)/float64(height))
	return int(math.Round(float64(width) * scale)), int(math.Round(float64(height) * scale)), true
}

// randomCoord returns a value in [margin, margin+span], so the far edge stays
// exactly one margin away from the screen edge.
func randomCoord(margin, span int) int {
	if span <= 0 {
		return margin
	}
	return margin + rand.Intn(span+1)
}
