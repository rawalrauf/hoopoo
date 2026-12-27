// hoopoo:summary=Print the current working directory of the active terminal window.
// hoopoo:hidden=true

package cmd_cmd_terminal_cwd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hoopoo/pkg/system/process"
)

type FocusedWindow struct {
	PID int `json:"pid"`
}

func Run(argv []string) {
	home := os.Getenv("HOME")
	if home == "" {
		home = "/"
	}

	output, err := exec.Command("niri", "msg", "--json", "focused-window").Output()
	if err != nil {
		fmt.Println(home)
		return
	}

	var window FocusedWindow
	if err := json.Unmarshal(output, &window); err != nil || window.PID == 0 {
		fmt.Println(home)
		return
	}

	childPIDs := process.GetChildPIDs(window.PID)
	if len(childPIDs) == 0 {
		fmt.Println(home)
		return
	}

	shellPID := childPIDs[len(childPIDs)-1]

	cwdLink := fmt.Sprintf("/proc/%d/cwd", shellPID)
	cwd, err := filepath.EvalSymlinks(cwdLink)
	if err != nil {
		fmt.Println(home)
		return
	}

	exeLink := fmt.Sprintf("/proc/%d/exe", shellPID)
	shell, err := filepath.EvalSymlinks(exeLink)
	if err != nil {
		fmt.Println(home)
		return
	}

	shellsData, err := os.ReadFile("/etc/shells")
	if err != nil {
		fmt.Println(home)
		return
	}

	isValidShell := false
	for _, line := range strings.Split(string(shellsData), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") && strings.Contains(shell, line) {
			isValidShell = true
			break
		}
	}

	if info, err := os.Stat(cwd); err == nil && info.IsDir() && isValidShell {
		fmt.Println(cwd)
	} else {
		fmt.Println(home)
	}
}
