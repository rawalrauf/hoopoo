// hoopoo:summary=Cycle to the next background for the current theme.
// hoopoo:args=
// hoopoo:examples=hoopoo theme bg next

package cmd_theme_bg_next

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"

	"hoopoo/pkg/notification"
	"hoopoo/pkg/system/paths"
	"hoopoo/pkg/system/process"
)

func Run(argv []string) {
	themeNamePath := filepath.Join(paths.UserConfig(), "hoopoo/current/theme.name")
	themeNameBytes, err := os.ReadFile(themeNamePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading theme name: %v\n", err)
		os.Exit(1)
	}
	themeName := string(themeNameBytes)

	themeBackgroundsPath := filepath.Join(paths.UserConfig(), "hoopoo/current/theme/backgrounds")
	userBackgroundsPath := filepath.Join(paths.UserConfig(), "hoopoo/backgrounds", themeName)
	currentBackgroundLink := filepath.Join(paths.UserConfig(), "hoopoo/current/background")

	var backgrounds []string

	for _, dir := range []string{userBackgroundsPath, themeBackgroundsPath} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				fullPath := filepath.Join(dir, entry.Name())
				backgrounds = append(backgrounds, fullPath)
			}
		}
	}

	sort.Strings(backgrounds)
	total := len(backgrounds)

	if total == 0 {
		notification.Send(notification.Options{
			Glyph:    "󰸉",
			Headline: "No background was found for theme",
			Timeout:  2000,
		})
		process.KillForce("swaybg")
		cmd := exec.Command("swaybg", "--color", "#000000")
		cmd.Stdout = nil
		cmd.Stderr = nil
		cmd.Start()
		return
	}

	currentBackground, _ := os.Readlink(currentBackgroundLink)

	index := -1
	for i, bg := range backgrounds {
		if bg == currentBackground {
			index = i
			break
		}
	}

	var newBackground string
	if index == -1 {
		newBackground = backgrounds[0]
	} else {
		nextIndex := (index + 1) % total
		newBackground = backgrounds[nextIndex]
	}

	os.Remove(currentBackgroundLink)
	if err := os.Symlink(newBackground, currentBackgroundLink); err != nil {
		fmt.Fprintf(os.Stderr, "error creating symlink: %v\n", err)
		os.Exit(1)
	}

	process.KillForce("swaybg")
	cmd := exec.Command("swaybg", "-i", currentBackgroundLink, "-m", "fill")
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to start swaybg: %v\n", err)
	}
}
