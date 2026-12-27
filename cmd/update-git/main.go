package cmd_update_git

// hoopoo:summary=Pull the latest Hoopoo git changes.

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	hoopooPath := paths.Hoopoo()

	// Check if HOOPOO_PATH is a git repo
	if !isGitRepo(hoopooPath) {
		fmt.Fprintf(os.Stderr, "Error: HOOPOO_PATH is not a git checkout: %s\n", hoopooPath)
		os.Exit(1)
	}

	// Check if current branch has an upstream
	upstream := getUpstream(hoopooPath)
	if upstream == "" {
		fmt.Println("\033[33m\nSkip Hoopoo update (current branch has no upstream)\033[0m")
		return
	}

	fmt.Println("\033[32mUpdate Hoopoo\033[0m")

	// Update time synchronization first
	exec.Command("hoopoo", "update", "time").Run()

	// Convert to blobless clone if needed (Omarchy optimization)
	convertToBloblessIfNeeded(hoopooPath)

	// Pull with autostash
	pullCmd := exec.Command("git", "-C", hoopooPath, "pull", "--autostash")
	pullCmd.Stdout = os.Stdout
	pullCmd.Stderr = os.Stderr
	if err := pullCmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error pulling: %v\n", err)
		os.Exit(1)
	}

	// Check for whitespace errors, reset if found
	diffCmd := exec.Command("git", "-C", hoopooPath, "--no-pager", "diff", "--check")
	if diffCmd.Run() != nil {
		exec.Command("git", "-C", hoopooPath, "reset", "--merge").Run()
	}

	// Restart niri to apply changes
	exec.Command("hoopoo", "restart", "niri").Run()
}

func isGitRepo(path string) bool {
	cmd := exec.Command("git", "-C", path, "rev-parse", "--is-inside-work-tree")
	cmd.Stdout = nil
	cmd.Stderr = nil
	return cmd.Run() == nil
}

func getUpstream(path string) string {
	cmd := exec.Command("git", "-C", path, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{upstream}")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

func convertToBloblessIfNeeded(path string) {
	// Get the remote name for the current branch
	cmd := exec.Command("git", "-C", path, "symbolic-ref", "-q", "HEAD")
	headOutput, err := cmd.Output()
	if err != nil {
		return // not on a branch, skip
	}

	cmd = exec.Command("git", "-C", path, "for-each-ref", "--format=%(upstream:remotename)", strings.TrimSpace(string(headOutput)))
	remoteOutput, err := cmd.Output()
	if err != nil {
		return
	}
	remote := strings.TrimSpace(string(remoteOutput))
	if remote == "" {
		return
	}

	// Check if remote URL exists
	cmd = exec.Command("git", "-C", path, "config", "remote."+remote+".url")
	if cmd.Run() != nil {
		return // no URL configured
	}

	// Check if already a promisor (blobless) repo
	cmd = exec.Command("git", "-C", path, "config", "remote."+remote+".promisor")
	if cmd.Run() == nil {
		return // already blobless, skip
	}

	// Convert to blobless clone (one-time optimization)
	fmt.Println("Converting to blobless clone (one-time optimization)...")
	fetchCmd := exec.Command("git", "-C", path, "fetch", "--filter=blob:none", remote)
	fetchCmd.Stdout = os.Stdout
	fetchCmd.Stderr = os.Stderr
	fetchCmd.Run() // ignore errors, non-critical
}
