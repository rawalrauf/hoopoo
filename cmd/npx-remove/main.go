// hoopoo:summary=Remove selected npx wrappers.
// hoopoo:group=npx
// hoopoo:name=remove

package cmd_npx_remove

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

func Run(argv []string) {
	homeDir, _ := os.UserHomeDir()
	binDir := filepath.Join(homeDir, ".local/bin")

	// Find all npx wrappers
	wrappers := make(map[string]string) // command -> package
	entries, err := os.ReadDir(binDir)
	if err != nil {
		fmt.Println("No npx wrappers to remove.")
		os.Exit(0)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		path := filepath.Join(binDir, entry.Name())
		if isNpxWrapper(path) {
			pkg := extractPackage(path)
			wrappers[entry.Name()] = pkg
		}
	}

	if len(wrappers) == 0 {
		fmt.Println("No npx wrappers to remove.")
		os.Exit(0)
	}

	// Find longest command name for alignment
	maxLen := 0
	for cmd := range wrappers {
		if len(cmd) > maxLen {
			maxLen = len(cmd)
		}
	}

	// Build display list with aligned arrows
	var displayNames []string
	for cmd, pkg := range wrappers {
		if pkg != "" {
			displayNames = append(displayNames, fmt.Sprintf("%-*s  →  %s", maxLen, cmd, pkg))
		} else {
			displayNames = append(displayNames, cmd)
		}
	}
	sort.Strings(displayNames)

	// Use gum choose for multi-select
	args := []string{"choose", "--no-limit", "--header", "Select npx wrappers to remove...", "--selected-prefix", "✗ "}
	args = append(args, displayNames...)

	gumCmd := exec.Command("gum", args...)
	gumCmd.Stderr = os.Stderr

	var out bytes.Buffer
	gumCmd.Stdout = &out

	if err := gumCmd.Run(); err != nil {
		os.Exit(0)
	}

	selected := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(selected) == 0 || selected[0] == "" {
		os.Exit(0)
	}

	// Remove selected wrappers
	for _, display := range selected {
		// Extract command from "command → package" or just "command"
		command := strings.TrimSpace(strings.Split(display, "→")[0])

		wrapperPath := filepath.Join(binDir, command)
		if err := os.Remove(wrapperPath); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to remove %s: %v\n", command, err)
			continue
		}

		if pkg := wrappers[command]; pkg != "" {
			fmt.Printf("Removed %s  →  %s\n", command, pkg)
		} else {
			fmt.Printf("Removed %s\n", command)
		}
	}
}

func isNpxWrapper(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lines := []string{}
	for i := 0; i < 3 && scanner.Scan(); i++ {
		lines = append(lines, scanner.Text())
	}

	if len(lines) < 3 {
		return false
	}

	return lines[0] == "#!/bin/bash" &&
		strings.HasPrefix(lines[1], "package=") &&
		strings.HasPrefix(lines[2], "command=")
}

func extractPackage(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "package=") {
			pkg := strings.TrimPrefix(line, "package=")
			return strings.Trim(pkg, `"`)
		}
	}
	return ""
}
