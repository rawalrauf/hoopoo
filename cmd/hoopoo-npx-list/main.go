// hoopoo:summary=List installed npx wrappers.
// hoopoo:group=npx
// hoopoo:name=list

package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	homeDir, _ := os.UserHomeDir()
	binDir := filepath.Join(homeDir, ".local/bin")

	entries, err := os.ReadDir(binDir)
	if err != nil {
		os.Exit(0)
	}

	type wrapper struct {
		command string
		pkg     string
	}
	var wrappers []wrapper

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		path := filepath.Join(binDir, entry.Name())
		if isNpxWrapper(path) {
			pkg := extractPackage(path)
			wrappers = append(wrappers, wrapper{entry.Name(), pkg})
		}
	}

	if len(wrappers) == 0 {
		fmt.Println("No npx wrappers installed")
		return
	}

	fmt.Printf("Installed npx wrappers (%d):\n\n", len(wrappers))
	for _, w := range wrappers {
		if w.pkg != "" {
			fmt.Printf("  %s  →  %s\n", w.command, w.pkg)
		} else {
			fmt.Printf("  %s\n", w.command)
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
