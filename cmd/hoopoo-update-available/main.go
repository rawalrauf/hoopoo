// hoopoo:summary=Check if a Hoopoo update is available.

package cmd_update_available

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	hoopooPath := paths.Hoopoo()
	
	latestTag := getRemoteLatestTag(hoopooPath)
	if latestTag == "" {
		fmt.Fprintln(os.Stderr, "Error: Could not retrieve latest tag.")
		os.Exit(1)
	}

	currentTag := getLocalLatestTag(hoopooPath)
	if currentTag == "" {
		fmt.Fprintln(os.Stderr, "Error: Could not retrieve current tag.")
		os.Exit(1)
	}

	if currentTag != latestTag {
		fmt.Printf("Hoopoo update available (%s)\n", latestTag)
		os.Exit(0)
	}

	fmt.Printf("Hoopoo is up to date (%s)\n", currentTag)
	os.Exit(1)
}

func getRemoteLatestTag(repoPath string) string {
	out, err := exec.Command("git", "-C", repoPath, "ls-remote", "--tags", "origin").Output()
	if err != nil {
		return ""
	}

	var tags []string
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, "{}") || line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			tag := strings.TrimPrefix(parts[1], "refs/tags/")
			tags = append(tags, tag)
		}
	}

	if len(tags) == 0 {
		return ""
	}

	sort.Slice(tags, func(i, j int) bool {
		return versionLess(tags[i], tags[j])
	})

	return tags[len(tags)-1]
}

func getLocalLatestTag(repoPath string) string {
	out, err := exec.Command("git", "-C", repoPath, "rev-list", "--tags", "--max-count=1").Output()
	if err != nil {
		return ""
	}
	commitHash := strings.TrimSpace(string(out))
	if commitHash == "" {
		return ""
	}

	out, err = exec.Command("git", "-C", repoPath, "describe", "--tags", commitHash).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func versionLess(a, b string) bool {
	aParts := strings.Split(strings.TrimPrefix(a, "v"), ".")
	bParts := strings.Split(strings.TrimPrefix(b, "v"), ".")

	for i := 0; i < len(aParts) && i < len(bParts); i++ {
		var aNum, bNum int
		fmt.Sscanf(aParts[i], "%d", &aNum)
		fmt.Sscanf(bParts[i], "%d", &bNum)
		if aNum != bNum {
			return aNum < bNum
		}
	}
	return len(aParts) < len(bParts)
}
