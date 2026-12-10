package ui

import (
	"fmt"
	"os"
	"os/exec"
)

// Confirm shows a gum confirmation prompt with the given message.
// Returns true if user confirms, false if user cancels.
func Confirm(message string) bool {
	cmd := exec.Command("gum", "confirm", message)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run() == nil
}

// ConfirmInstall shows a confirmation prompt for installing an item.
// Example: ConfirmInstall("Firefox") -> "Install Firefox?"
func ConfirmInstall(itemName string) bool {
	return Confirm(fmt.Sprintf("Install %s?", itemName))
}

// ConfirmRemove shows a confirmation prompt for removing an item.
// Example: ConfirmRemove("Firefox") -> "Remove Firefox?"
func ConfirmRemove(itemName string) bool {
	return Confirm(fmt.Sprintf("Remove %s?", itemName))
}
