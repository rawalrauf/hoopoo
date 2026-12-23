// hoopoo:summary=Install a new theme interactively
// hoopoo:args=
// hoopoo:examples=hoopoo theme install

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"hoopoo/pkg/system/paths"
)

type ThemeMetadata struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Author      string   `json:"author"`
	Tags        []string `json:"tags"`
}

type ThemesManifest struct {
	Themes []ThemeMetadata `json:"themes"`
}

const officialThemesRepo = "https://github.com/rawalrauf/hoopoo-themes"
const themesManifestURL = "https://raw.githubusercontent.com/rawalrauf/hoopoo-themes/main/themes.json"

func main() {
	fmt.Println("\033[32mInstall themes from official store, custom URLs, or local directories.\n\033[0m")

	options := []string{
		"Browse Official Themes",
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
	case "Browse Official Themes":
		installOfficialTheme()
	case "Install from URL":
		installFromURL()
	case "Install from Local Directory":
		installFromLocal()
	}
}

func installOfficialTheme() {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(themesManifestURL)
	if err != nil {
		fmt.Println("\n\033[31mError: Could not fetch themes list. Check internet connection.\033[0m")
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("\n\033[31mError: Could not read themes data.\033[0m")
		os.Exit(1)
	}

	var manifest ThemesManifest
	if err := json.Unmarshal(body, &manifest); err != nil {
		fmt.Println("\n\033[31mError: Invalid themes data format.\033[0m")
		os.Exit(1)
	}

	if len(manifest.Themes) == 0 {
		fmt.Println("\n\033[33mNo official themes available.\033[0m")
		os.Exit(0)
	}

	var choices []string
	for _, theme := range manifest.Themes {
		line := fmt.Sprintf("%s - %s", theme.Name, theme.Description)
		choices = append(choices, line)
	}

	cmd := exec.Command("gum", "choose", "--header", "Select a theme:")
	cmd.Args = append(cmd.Args, choices...)
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr

	output, err := cmd.Output()
	if err != nil {
		os.Exit(0)
	}

	selected := strings.TrimSpace(string(output))
	var selectedTheme *ThemeMetadata
	for _, theme := range manifest.Themes {
		line := fmt.Sprintf("%s - %s", theme.Name, theme.Description)
		if line == selected {
			selectedTheme = &theme
			break
		}
	}

	if selectedTheme == nil {
		os.Exit(0)
	}

	themesDir := filepath.Join(paths.UserConfig(), "hoopoo", "themes")
	os.MkdirAll(themesDir, 0755)

	destDir := filepath.Join(themesDir, selectedTheme.ID)
	if _, err := os.Stat(destDir); err == nil {
		fmt.Printf("\n\033[33mTheme '%s' is already installed.\033[0m\n", selectedTheme.Name)
		os.Exit(0)
	}

	tempDir := filepath.Join(os.TempDir(), "hoopoo-theme-"+selectedTheme.ID)
	os.RemoveAll(tempDir)

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	cloneCmd := exec.CommandContext(ctx, "git", "clone",
		"--filter=blob:none",
		"--sparse",
		"--depth=1",
		officialThemesRepo,
		tempDir)
	cloneCmd.Stdout = os.Stdout
	cloneCmd.Stderr = os.Stderr

	if err := cloneCmd.Run(); err != nil {
		os.RemoveAll(tempDir)
		if ctx.Err() == context.DeadlineExceeded {
			fmt.Println("\n\033[31mError: Download timed out. Check internet connection or try again later.\033[0m")
		} else {
			fmt.Println("\n\033[31mError: Failed to clone theme repository.\033[0m")
		}
		os.Exit(1)
	}

	sparseCtx, sparseCancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer sparseCancel()

	sparseCmd := exec.CommandContext(sparseCtx, "git", "sparse-checkout", "set", selectedTheme.ID)
	sparseCmd.Dir = tempDir
	sparseCmd.Stdout = os.Stdout
	sparseCmd.Stderr = os.Stderr

	if err := sparseCmd.Run(); err != nil {
		os.RemoveAll(tempDir)
		if sparseCtx.Err() == context.DeadlineExceeded {
			fmt.Println("\n\033[31mError: Download timed out. Check internet connection or try again later.\033[0m")
		} else {
			fmt.Println("\n\033[31mError: Failed to checkout theme files.\033[0m")
		}
		os.Exit(1)
	}

	themeSrcDir := filepath.Join(tempDir, selectedTheme.ID)
	if _, err := os.Stat(themeSrcDir); os.IsNotExist(err) {
		os.RemoveAll(tempDir)
		fmt.Println("\n\033[31mError: Theme files not found in repository.\033[0m")
		os.Exit(1)
	}

	cpCmd := exec.Command("cp", "-r", themeSrcDir, destDir)
	if err := cpCmd.Run(); err != nil {
		os.RemoveAll(tempDir)
		fmt.Printf("\n\033[31mError: Failed to install theme: %v\033[0m\n", err)
		os.Exit(1)
	}

	os.RemoveAll(tempDir)

	fmt.Printf("\n\033[32mTheme '%s' installed successfully!\033[0m\n\n", selectedTheme.Name)

	cmd = exec.Command("gum", "confirm", "Apply this theme now?")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if cmd.Run() == nil {
		applyCmd := exec.Command("hoopoo", "theme", "set", selectedTheme.ID)
		applyCmd.Stdout = os.Stdout
		applyCmd.Stderr = os.Stderr
		applyCmd.Run()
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
	cloneCmd.Stderr = os.Stderr

	if err := cloneCmd.Run(); err != nil {
		os.RemoveAll(destDir)
		fmt.Println("\n\033[31mError: Failed to clone theme repository.\033[0m")
		os.Exit(1)
	}

	fmt.Printf("\n\033[32mTheme '%s' installed successfully!\033[0m\n\n", themeName)

	cmd = exec.Command("gum", "confirm", "Apply this theme now?")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if cmd.Run() == nil {
		applyCmd := exec.Command("hoopoo", "theme", "set", themeName)
		applyCmd.Stdout = os.Stdout
		applyCmd.Stderr = os.Stderr
		applyCmd.Run()
	}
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

	fmt.Printf("\n\033[32mTheme '%s' installed successfully!\033[0m\n\n", themeName)

	cmd = exec.Command("gum", "confirm", "Apply this theme now?")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr

	if cmd.Run() == nil {
		applyCmd := exec.Command("hoopoo", "theme", "set", themeName)
		applyCmd.Stdout = os.Stdout
		applyCmd.Stderr = os.Stderr
		applyCmd.Run()
	}
}
