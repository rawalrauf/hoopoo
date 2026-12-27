// hoopoo:summary=Manage installed themes (install, remove, update).
// hoopoo:args=
// hoopoo:examples=hoopoo theme manage

package cmd_theme_manage

import (
	"os"
	"os/exec"
	"strings"
)

func Run(argv []string) {
	options := []string{
		"Install Theme",
		"Remove Theme",
		"Update Themes",
	}

	cmd := exec.Command("gum", "choose", "--header", "Manage Custom Themes")
	cmd.Args = append(cmd.Args, options...)
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr

	output, err := cmd.Output()
	if err != nil {
		os.Exit(0)
	}

	choice := strings.TrimSpace(string(output))

	var subCmd *exec.Cmd
	switch choice {
	case "Install Theme":
		subCmd = exec.Command("hoopoo", "theme", "install")
	case "Remove Theme":
		subCmd = exec.Command("hoopoo", "theme", "remove")
	case "Update Themes":
		subCmd = exec.Command("hoopoo", "theme", "update")
	default:
		os.Exit(0)
	}

	subCmd.Stdin = os.Stdin
	subCmd.Stdout = os.Stdout
	subCmd.Stderr = os.Stderr
	subCmd.Run()
}
