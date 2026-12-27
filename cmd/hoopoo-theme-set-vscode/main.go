// hoopoo:summary=Sync Hoopoo theme to VS Code, VSCodium, and Cursor.
// hoopoo:args=
// hoopoo:examples=hoopoo theme set vscode
// hoopoo:hidden=true

package cmd_theme_set_vscode

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"hoopoo/pkg/system/paths"
	"hoopoo/pkg/toggle"
)

type VSCodeTheme struct {
	Name      string `json:"name"`
	Extension string `json:"extension"`
}

func Run(argv []string) {
	vsCodeTheme := filepath.Join(paths.UserConfig(), "hoopoo/current/theme/vscode.json")

	if !toggle.Enabled("skip-vscode-theme-changes") {
		setTheme("code", filepath.Join(paths.UserConfig(), "Code/User/settings.json"), vsCodeTheme)
		setTheme("code", filepath.Join(paths.UserConfig(), "Code - OSS/User/settings.json"), vsCodeTheme)
	}

	if !toggle.Enabled("skip-vscode-insiders-theme-changes") {
		setTheme("code-insiders", filepath.Join(paths.UserConfig(), "Code - Insiders/User/settings.json"), vsCodeTheme)
	}

	if !toggle.Enabled("skip-codium-theme-changes") {
		setTheme("codium", filepath.Join(paths.UserConfig(), "VSCodium/User/settings.json"), vsCodeTheme)
	}

	if !toggle.Enabled("skip-cursor-theme-changes") {
		setTheme("cursor", filepath.Join(paths.UserConfig(), "Cursor/User/settings.json"), vsCodeTheme)
	}
}

func setTheme(editorCmd, settingsPath, themePath string) {
	if _, err := exec.LookPath(editorCmd); err != nil {
		return
	}

	var theme VSCodeTheme
	if content, err := os.ReadFile(themePath); err == nil {
		json.Unmarshal(content, &theme)

		if theme.Extension != "" {
			installedExtensions, _ := exec.Command(editorCmd, "--list-extensions").Output()
			if !strings.Contains(string(installedExtensions), theme.Extension) {
				exec.Command(editorCmd, "--install-extension", theme.Extension).Run()
			}
		}

		os.MkdirAll(filepath.Dir(settingsPath), 0755)

		content, err := os.ReadFile(settingsPath)
		if err != nil {
			content = []byte("{\n}\n")
		}

		settings := string(content)

		if !strings.Contains(settings, `"workbench.colorTheme"`) {
			re := regexp.MustCompile(`\{`)
			settings = re.ReplaceAllString(settings, `{ "workbench.colorTheme": "",`)
		}

		re := regexp.MustCompile(`"workbench\.colorTheme"\s*:\s*"[^"]*"`)
		settings = re.ReplaceAllString(settings, `"workbench.colorTheme": "`+theme.Name+`"`)

		os.WriteFile(settingsPath, []byte(settings), 0644)
	} else {
		if content, err := os.ReadFile(settingsPath); err == nil {
			settings := string(content)
			re := regexp.MustCompile(`"workbench\.colorTheme"\s*:[^,}]*,?`)
			settings = re.ReplaceAllString(settings, "")
			os.WriteFile(settingsPath, []byte(settings), 0644)
		}
	}
}
