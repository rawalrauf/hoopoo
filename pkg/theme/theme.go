// Theme utilities and path helpers

package theme

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"hoopoo/pkg/system/paths"
)

// CurrentThemePath returns the path to the current active theme directory
func CurrentThemePath() string {
	return filepath.Join(paths.UserConfig(), "hoopoo/current/theme")
}

// CurrentThemeNamePath returns the path to the file storing the current theme name
func CurrentThemeNamePath() string {
	return filepath.Join(paths.UserConfig(), "hoopoo/current/theme.name")
}

// NextThemePath returns the path to the next theme staging directory
func NextThemePath() string {
	return filepath.Join(paths.UserConfig(), "hoopoo/current/next-theme")
}

// UserThemesPath returns the path to user-installed themes
func UserThemesPath() string {
	return filepath.Join(paths.UserConfig(), "hoopoo/themes")
}

// HoopooThemesPath returns the path to built-in Hoopoo themes
func HoopooThemesPath() string {
	return filepath.Join(paths.Hoopoo(), "themes")
}

// FormatThemeName converts a theme name to display format
// Example: "tokyo-night" -> "Tokyo Night"
func FormatThemeName(name string) string {
	parts := strings.Split(name, "-")
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, " ")
}

// NormalizeThemeName converts a theme name to filesystem format
// Example: "Tokyo Night" -> "tokyo-night"
func NormalizeThemeName(name string) string {
	re := regexp.MustCompile(`<[^>]+>`)
	name = re.ReplaceAllString(name, "")
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "-")
	return name
}

// Exists checks if a theme exists in either user or hoopoo themes
func Exists(name string) bool {
	hoopooTheme := filepath.Join(HoopooThemesPath(), name)
	userTheme := filepath.Join(UserThemesPath(), name)

	if _, err := os.Stat(hoopooTheme); err == nil {
		return true
	}
	if _, err := os.Stat(userTheme); err == nil {
		return true
	}
	return false
}

// CopyDir recursively copies a directory
func CopyDir(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			os.MkdirAll(dstPath, 0755)
			CopyDir(srcPath, dstPath)
		} else {
			content, err := os.ReadFile(srcPath)
			if err == nil {
				os.WriteFile(dstPath, content, 0644)
			}
		}
	}
	return nil
}
