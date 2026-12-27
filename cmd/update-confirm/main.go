// hoopoo:summary=Prompt for confirmation before starting an update.

package cmd_update_confirm

import (
	"fmt"
	"os"
	"os/exec"
)

func Run(argv []string) {
	// Show warning box
	styleCmd := exec.Command("gum", "style",
		"--border", "normal",
		"--padding", "1 2",
		"Ready to update?",
		"",
		"• You cannot stop the update once you start!",
		"• Make sure you're connected to power or have a full battery",
		"",
		"What's new: https://github.com/rawalrauf/hoopoo/releases",
	)
	styleCmd.Stdout = os.Stdout
	styleCmd.Stderr = os.Stderr
	styleCmd.Run()

	fmt.Println()

	// Prompt for confirmation
	confirmCmd := exec.Command("gum", "confirm", "Continue with update?")
	confirmCmd.Stdin = os.Stdin
	confirmCmd.Stdout = os.Stdout
	confirmCmd.Stderr = os.Stderr

	if err := confirmCmd.Run(); err != nil {
		fmt.Println("Update cancelled")
		os.Exit(1)
	}
}
