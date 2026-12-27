// hoopoo:summary=Prompt for text input with Walker.
// hoopoo:group=menu
// hoopoo:name=input
// hoopoo:args=prompt [walker args...]
// hoopoo:examples=hoopoo menu input Reminder | hoopoo menu input "Reminder in minutes" --width 400

package cmd_menu_input

import (
	"os"
	"os/exec"
)

func Run(argv []string) {
	prompt := "Input"
	if (len(argv)+1) > 1 {
		prompt = argv[0]
	}

	args := []string{"--dmenu", "--inputonly", "--width", "295", "--minheight", "1", "--maxheight", "1", "-p", prompt + "…"}
	if (len(argv)+1) > 2 {
		args = append(args, argv[1:]...)
	}

	cmd := exec.Command("hoopoo", "launch", "walker")
	cmd.Args = append(cmd.Args, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = nil // Suppress stderr (like bash 2>/dev/null)

	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}
