// hoopoo:summary=Update user-installed git themes.
// hoopoo:args=
// hoopoo:examples=hoopoo theme update

package cmd_theme_update

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	themesDir := filepath.Join(paths.UserConfig(), "hoopoo/themes")

	entries, err := os.ReadDir(themesDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "No themes directory found.")
		os.Exit(1)
	}

	updatedCount := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			continue
		}

		themeDir := filepath.Join(themesDir, entry.Name())
		gitDir := filepath.Join(themeDir, ".git")

		if _, err := os.Stat(gitDir); os.IsNotExist(err) {
			continue
		}

		fmt.Printf("Updating: %s\n", entry.Name())
		cmd := exec.Command("git", "pull")
		cmd.Dir = themeDir
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "  Failed to update %s: %v\n", entry.Name(), err)
			continue
		}
		updatedCount++
	}

	if updatedCount == 0 {
		fmt.Println("No git-based themes to update.")
	}
}
