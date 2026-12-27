package cmd_state

import (
	"fmt"
	"os"
	"path/filepath"

	"hoopoo/pkg/system/paths"
)

// hoopoo:summary=Manage persistent state files for Hoopoo toggles and settings.
// hoopoo:args=<set|clear> <state-name-or-pattern>
// hoopoo:hidden=true

func Run(argv []string) {
	if (len(argv)+1) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo state <set|clear> <state-name-or-pattern>")
		os.Exit(1)
	}

	command := argv[0]
	stateName := argv[1]

	stateDir := paths.State()
	if err := os.MkdirAll(stateDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to create state directory: %v\n", err)
		os.Exit(1)
	}

	switch command {
	case "set":
		statePath := filepath.Join(stateDir, stateName)
		file, err := os.Create(statePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: failed to create state file: %v\n", err)
			os.Exit(1)
		}
		file.Close()

	case "clear":
		pattern := filepath.Join(stateDir, stateName)
		matches, err := filepath.Glob(pattern)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: invalid pattern: %v\n", err)
			os.Exit(1)
		}

		for _, match := range matches {
			info, err := os.Stat(match)
			if err != nil {
				continue
			}
			if info.Mode().IsRegular() {
				os.Remove(match)
			}
		}

	default:
		fmt.Fprintf(os.Stderr, "error: unknown command '%s'\n", command)
		fmt.Fprintln(os.Stderr, "Usage: hoopoo state <set|clear> <state-name-or-pattern>")
		os.Exit(1)
	}
}
