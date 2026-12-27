// hoopoo:summary=Install a new theme interactively.
// hoopoo:args=
// hoopoo:examples=hoopoo theme install

package cmd_theme_install

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	fmt.Println("\033[32mInstall themes from Git URLs or local directories.\n\033[0m")

	options := []string{
		"Install from URL",
		"Install from Local Directory",
	}

	cmd := exec.Command("gum", "choose")
	cmd.Args = append(cmd.Args, options...)
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr

	output, err := cmd.Output()
	if err != nil {
		os.Exit(0)
	}

	choice := strings.TrimSpace(string(output))

	switch choice {
	case "Install from URL":
		installFromURL()
	case "Install from Local Directory":
		installFromLocal()
	}
}


func installFromURL() {
	cmd := exec.Command("gum", "input", "--prompt", "Git URL> ", "--placeholder", "https://github.com/user/theme-name")
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr

	output, err := cmd.Output()
	if err != nil {
		os.Exit(0)
	}

	url := strings.TrimSpace(string(output))
	if url == "" {
		os.Exit(0)
	}

	themeName := filepath.Base(url)
	themeName = strings.TrimSuffix(themeName, ".git")

	themesDir := filepath.Join(paths.UserConfig(), "hoopoo", "themes")
	os.MkdirAll(themesDir, 0755)

	destDir := filepath.Join(themesDir, themeName)
	if _, err := os.Stat(destDir); err == nil {
		fmt.Printf("\n\033[33mTheme '%s' already exists.\033[0m\n", themeName)
		os.Exit(0)
	}

	cloneCmd := exec.Command("git", "clone", "--depth=1", url, destDir)
	cloneCmd.Stdout = os.Stdout
	cloneCmd.Stderr = os.Stderr

	if err := cloneCmd.Run(); err != nil {
		os.RemoveAll(destDir)
		fmt.Println("\n\033[31mError: Failed to clone theme repository.\033[0m")
		os.Exit(1)
	}

	fmt.Printf("\n\033[32mTheme '%s' installed successfully!\033[0m\n", themeName)
	fmt.Printf("Apply it via: \033[36mhoopoo theme set %s\033[0m or through the theme switcher.\n\n", themeName)
}

func installFromLocal() {
	fmt.Println("\033[36mSelect a theme directory using your file manager\033[0m")

	cmd := exec.Command("hoopoo", "file", "select", "--directory", "--title", "Select theme directory")
	output, err := cmd.Output()
	if err != nil {
		os.Exit(0)
	}

	sourceDir := strings.TrimSpace(string(output))
	if sourceDir == "" {
		os.Exit(0)
	}

	themeName := filepath.Base(sourceDir)

	themesDir := filepath.Join(paths.UserConfig(), "hoopoo", "themes")
	os.MkdirAll(themesDir, 0755)

	destDir := filepath.Join(themesDir, themeName)
	if _, err := os.Stat(destDir); err == nil {
		fmt.Printf("\n\033[33mTheme '%s' already exists.\033[0m\n", themeName)
		os.Exit(0)
	}

	cpCmd := exec.Command("cp", "-r", sourceDir, destDir)
	if err := cpCmd.Run(); err != nil {
		fmt.Printf("\n\033[31mError: Failed to copy theme: %v\033[0m\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n\033[32mTheme '%s' installed successfully!\033[0m\n", themeName)
	fmt.Printf("Apply it via: \033[36mhoopoo theme set %s\033[0m or through the theme switcher.\n\n", themeName)
}
