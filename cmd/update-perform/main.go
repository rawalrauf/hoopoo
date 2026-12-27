// hoopoo:summary=Run the full Hoopoo update pipeline.
// hoopoo:requires-sudo=true

package cmd_update_perform

import (
	"fmt"
	"os"
	"os/exec"

	"hoopoo/pkg/system/process"
)

func Run(argv []string) {
	// Ensure idle lock doesn't trigger during updates
	process.Kill("swayidle")

	// Run all update steps in order
	steps := []struct {
		name    string
		command []string
	}{
		{"Update keyring", []string{"hoopoo", "update", "keyring"}},
		{"Update mirror list", []string{"hoopoo", "update", "mirrors"}},
		{"Reset waybar update icon", []string{"hoopoo", "update", "available", "reset"}},
		{"Update system packages", []string{"hoopoo", "update", "system", "pkgs"}},
		{"Run migrations", []string{"hoopoo", "migrate"}},
		{"Update AUR packages", []string{"hoopoo", "update", "aur", "pkgs"}},
		{"Update Flatpak packages", []string{"hoopoo", "update", "flatpak", "pkgs"}},
		{"Remove orphan packages", []string{"hoopoo", "update", "orphan", "pkgs"}},
		{"Run post-update hook", []string{"hoopoo", "hook", "post-update"}},
		{"Analyze update logs", []string{"hoopoo", "update", "analyze", "logs"}},
		{"Check restart requirements", []string{"hoopoo", "update", "restart"}},
	}

	for _, step := range steps {
		if err := runStep(step.command); err != nil {
			fmt.Fprintf(os.Stderr, "error in %s: %v\n", step.name, err)
			os.Exit(1)
		}
	}

	// Re-enable idle lock after updates
	exec.Command("hoopoo", "restart", "swayidle").Run()
}

func runStep(command []string) error {
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}
