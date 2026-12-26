// hoopoo:summary=Run a named hook from ~/.config/hoopoo/hooks/<name> and ~/.config/hoopoo/hooks/<name>.d/.
// hoopoo:args=[name] [args...]

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo hook [name] [args...]")
		os.Exit(1)
	}

	hookName := os.Args[1]
	
	// Validate hook name (no slashes, not . or ..)
	if hookName == "" || strings.Contains(hookName, "/") || hookName == "." || hookName == ".." {
		fmt.Fprintf(os.Stderr, "Invalid hook name: %s\n", hookName)
		os.Exit(2)
	}

	homeDir, _ := os.UserHomeDir()
	hookPath := filepath.Join(homeDir, ".config/hoopoo/hooks", hookName)
	hookDir := hookPath + ".d"
	args := os.Args[2:]

	// Run single hook file if exists
	if _, err := os.Stat(hookPath); err == nil {
		cmd := exec.Command("bash", hookPath)
		cmd.Args = append(cmd.Args, args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Hook failed: %s\n", hookPath)
		}
	}

	// Run all hooks in .d directory
	entries, err := os.ReadDir(hookDir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		
		name := entry.Name()
		if strings.HasSuffix(name, ".sample") {
			continue
		}

		hookFile := filepath.Join(hookDir, name)
		cmd := exec.Command("bash", hookFile)
		cmd.Args = append(cmd.Args, args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Hook failed: %s\n", hookFile)
		}
	}
}
