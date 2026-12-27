// hoopoo:summary=Install a hook into ~/.config/hoopoo/hooks/<type>.d/
// hoopoo:group=hook
// hoopoo:name=install
// hoopoo:args=<type> <file>
// hoopoo:examples=hoopoo hook install post-update ~/my-hook

package cmd_hook_install

import (
	"fmt"
	"os"
	"path/filepath"
)

func Run(argv []string) {
	if (len(argv)+1) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo hook install <type> <file>")
		os.Exit(1)
	}

	hookType := argv[0]
	hookFile := argv[1]

	if _, err := os.Stat(hookFile); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Hook file not found: %s\n", hookFile)
		os.Exit(1)
	}

	homeDir, _ := os.UserHomeDir()
	hookDir := filepath.Join(homeDir, ".config/hoopoo/hooks", hookType+".d")
	hookName := filepath.Base(hookFile)
	hookPath := filepath.Join(hookDir, hookName)

	if err := os.MkdirAll(hookDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create hook directory: %v\n", err)
		os.Exit(1)
	}

	content, err := os.ReadFile(hookFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read hook file: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(hookPath, content, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to install hook: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Installed %s hook: %s\n", hookType, hookPath)
}
