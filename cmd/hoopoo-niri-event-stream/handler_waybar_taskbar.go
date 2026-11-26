// Stateless handler: signals Waybar to update taskbar module on window changes

package main

import (
	"hoopoo/pkg/system/process"
)

type WaybarTaskbarHandler struct{}

func (h *WaybarTaskbarHandler) Handle(event map[string]interface{}, stream <-chan map[string]interface{}) {
	// Check if event is window-related
	_, isWindowsChanged := event["WindowsChanged"]
	_, isWindowFocusChanged := event["WindowFocusChanged"]
	_, isWindowOpenedOrChanged := event["WindowOpenedOrChanged"]
	_, isWindowClosedOrChanged := event["WindowClosedOrChanged"]
	_, isWorkspacesChanged := event["WorkspacesChanged"]
	
	if isWindowsChanged || isWindowFocusChanged || isWindowOpenedOrChanged || isWindowClosedOrChanged || isWorkspacesChanged {
		// Signal Waybar to update all modules (RTMIN+8)
		process.SendSignal("RTMIN+8", "waybar")
	}
}
