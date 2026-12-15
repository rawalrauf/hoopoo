package main

// hoopoo:summary=Ensure Waybar icon offering the available update is removed.

import (
	"hoopoo/pkg/system/process"
)

func main() {
	// Signal waybar to remove update icon (SIGRTMIN+7)
	process.SendSignal("RTMIN+7", "waybar")
}
