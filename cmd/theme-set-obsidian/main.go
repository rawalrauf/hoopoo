// hoopoo:summary=Sync Hoopoo theme to all Obsidian vaults.
// hoopoo:args=
// hoopoo:examples=hoopoo theme set obsidian
// hoopoo:hidden=true

package cmd_theme_set_obsidian

import (
	"encoding/json"
	"os"
	"path/filepath"

	"hoopoo/pkg/system/paths"
)

type ObsidianConfig struct {
	Vaults map[string]VaultInfo `json:"vaults"`
}

type VaultInfo struct {
	Path string `json:"path"`
}

func Run(argv []string) {
	themeDir := filepath.Join(paths.UserConfig(), "hoopoo/current/theme")
	cssPath := filepath.Join(themeDir, "obsidian.css")

	if _, err := os.Stat(cssPath); os.IsNotExist(err) {
		return
	}

	configPath := filepath.Join(paths.UserConfig(), "obsidian/obsidian.json")
	configData, err := os.ReadFile(configPath)
	if err != nil {
		return
	}

	var config ObsidianConfig
	if err := json.Unmarshal(configData, &config); err != nil {
		return
	}

	cssContent, _ := os.ReadFile(cssPath)

	for _, vault := range config.Vaults {
		obsidianDir := filepath.Join(vault.Path, ".obsidian")
		if _, err := os.Stat(obsidianDir); os.IsNotExist(err) {
			continue
		}

		hoopooThemeDir := filepath.Join(obsidianDir, "themes/Hoopoo")
		os.MkdirAll(hoopooThemeDir, 0755)

		manifestPath := filepath.Join(hoopooThemeDir, "manifest.json")
		if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
			manifest := `{
  "name": "Hoopoo",
  "version": "1.0.0",
  "minAppVersion": "0.16.0",
  "description": "Automatically syncs with your current Hoopoo system theme colors and fonts",
  "author": "Hoopoo",
  "authorUrl": "https://github.com/rawalrauf/hoopoo"
}
`
			os.WriteFile(manifestPath, []byte(manifest), 0644)
		}

		themePath := filepath.Join(hoopooThemeDir, "theme.css")
		os.WriteFile(themePath, cssContent, 0644)
	}
}
