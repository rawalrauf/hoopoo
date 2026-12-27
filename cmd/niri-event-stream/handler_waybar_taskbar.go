// Stateless handler: signals Waybar to update taskbar module on window changes

package cmd_niri_event_stream

import (
	"hoopoo/pkg/system/process"
)

type WaybarTaskbarHandler struct{}

func (h *WaybarTaskbarHandler) Handle(event map[string]interface{}, stream <-chan map[string]interface{}) {
	// Check if event is window-related
	_, isWindowsChanged := event["WindowsChanged"]
	_, isWindowFocusChanged := event["WindowFocusChanged"]
	_, isWindowOpenedOrChanged := event["WindowOpenedOrChanged"]
	_, isWindowClosed := event["WindowClosed"]
	_, isWorkspacesChanged := event["WorkspacesChanged"]
	
	if isWindowsChanged || isWindowFocusChanged || isWindowOpenedOrChanged || isWindowClosed || isWorkspacesChanged {
		// Signal Waybar to update the taskbar module (RTMIN+12)
		process.SendSignal("RTMIN+12", "waybar")
	}
}
