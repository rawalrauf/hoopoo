// Package channels provides update channel and version management utilities
package channels

import (
	"os/exec"
	"strings"

	"hoopoo/pkg/system/paths"
)

// GetCurrentBranch returns the current git branch name
func GetCurrentBranch() string {
	cmd := exec.Command("git", "-C", paths.Hoopoo(), "rev-parse", "--abbrev-ref", "HEAD")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

// GetCurrentChannel returns the update channel (stable/dev) based on git branch
func GetCurrentChannel() string {
	branch := GetCurrentBranch()

	switch branch {
	case "master", "main":
		return "stable"
	case "dev":
		return "dev"
	default:
		if branch == "" {
			return "stable"
		}
		return branch
	}
}
