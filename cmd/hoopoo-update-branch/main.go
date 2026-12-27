// hoopoo:summary=Switch Hoopoo branches and update from the selected branch.
// hoopoo:args=<branch>

package cmd_update_branch

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo update branch <branch>")
		fmt.Fprintln(os.Stderr, "Example: hoopoo update branch master")
		os.Exit(1)
	}

	branch := argv[0]
	hoopooPath := paths.Hoopoo()

	// Snapshot before switching (ignore command not found)
	cmd := exec.Command("hoopoo", "snapshot", "create")
	cmd.Run()

	// Check if working directory is dirty
	stashed := false
	if hasChanges(hoopooPath) {
		stashed = true
		if err := stashChanges(hoopooPath, branch); err != nil {
			fmt.Fprintf(os.Stderr, "error: failed to stash changes: %v\n", err)
			os.Exit(1)
		}
	}

	// Switch branches
	if err := switchBranch(hoopooPath, branch); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to switch to %s: %v\n", branch, err)
		os.Exit(1)
	}

	// Refresh package mirrors based on branch
	repo := getRepoForBranch(branch)
	if err := refreshMirrors(repo); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to refresh mirrors: %v\n", err)
		os.Exit(1)
	}

	// Reapply stash if we made one
	if stashed {
		if err := popStash(hoopooPath); err != nil {
			fmt.Println("⚠️  Conflicts when applying stash — stash kept")
		}
	}

	// Update the system from the new branch
	cmd = exec.Command("hoopoo", "update", "perform")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}

func hasChanges(repoPath string) bool {
	cmd := exec.Command("git", "-C", repoPath, "diff", "--quiet")
	if cmd.Run() != nil {
		return true
	}
	cmd = exec.Command("git", "-C", repoPath, "diff", "--cached", "--quiet")
	return cmd.Run() != nil
}

func stashChanges(repoPath, branch string) error {
	msg := fmt.Sprintf("Autostash before switching to %s", branch)
	return exec.Command("git", "-C", repoPath, "stash", "push", "-u", "-m", msg).Run()
}

func switchBranch(repoPath, branch string) error {
	return exec.Command("git", "-C", repoPath, "switch", branch).Run()
}

func popStash(repoPath string) error {
	out, err := exec.Command("git", "-C", repoPath, "stash", "pop").CombinedOutput()
	if err != nil && strings.Contains(string(out), "CONFLICT") {
		return fmt.Errorf("conflicts")
	}
	return err
}

func getRepoForBranch(branch string) string {
	switch branch {
	case "master", "main":
		return "stable"
	case "dev":
		return "edge"
	default:
		return "stable"
	}
}

func refreshMirrors(repo string) error {
	return exec.Command("hoopoo", "refresh", "pacman", repo).Run()
}
