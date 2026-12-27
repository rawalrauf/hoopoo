// hoopoo:summary=Install background images to the current theme
// hoopoo:args=[image-paths-or-urls...]
// hoopoo:examples=hoopoo theme bg install | hoopoo theme bg install ~/Pictures/wallpaper.jpg | hoopoo theme bg install https://example.com/bg.jpg

package cmd_theme_bg_install

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hoopoo/pkg/portal"
	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	themeNamePath := filepath.Join(paths.UserConfig(), "hoopoo", "current", "theme.name")
	themeName, err := os.ReadFile(themeNamePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: could not read current theme name")
		os.Exit(1)
	}

	destDir := filepath.Join(paths.UserConfig(), "hoopoo", "backgrounds", strings.TrimSpace(string(themeName)))
	os.MkdirAll(destDir, 0755)

	var files []string

	if (len(argv)+1) == 1 {
		selected, err := portal.SelectFiles(portal.FileSelectOptions{
			Title:      "Select background images",
			Extensions: []string{"jpg", "jpeg", "png", "webp", "gif", "bmp", "avif"},
			Multiple:   true,
		})
		if err != nil {
			os.Exit(0)
		}
		files = selected
	} else {
		files = argv
	}

	var lastInstalled string
	for _, file := range files {
		var sourcePath string
		var isURL bool

		if strings.HasPrefix(file, "http://") || strings.HasPrefix(file, "https://") {
			isURL = true
			tmpFile, err := os.CreateTemp("", "bg-download-*")
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: failed to create temp file: %v\n", err)
				continue
			}
			sourcePath = tmpFile.Name()
			tmpFile.Close()

			resp, err := http.Get(file)
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: failed to download %s: %v\n", file, err)
				os.Remove(sourcePath)
				continue
			}
			defer resp.Body.Close()

			out, err := os.Create(sourcePath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: failed to create temp file: %v\n", err)
				os.Remove(sourcePath)
				continue
			}
			io.Copy(out, resp.Body)
			out.Close()
		} else {
			if _, err := os.Stat(file); err != nil {
				fmt.Fprintf(os.Stderr, "error: file not found: %s\n", file)
				continue
			}
			sourcePath = file
		}

		ext := detectImageExtension(sourcePath)
		if ext == "" {
			fmt.Fprintf(os.Stderr, "error: could not detect image format for: %s\n", file)
			if isURL {
				os.Remove(sourcePath)
			}
			continue
		}

		basename := filepath.Base(file)
		if isURL {
			if idx := strings.Index(basename, "?"); idx != -1 {
				basename = basename[:idx]
			}
		}

		currentExt := filepath.Ext(basename)
		if currentExt != "" {
			basename = strings.TrimSuffix(basename, currentExt)
		}

		if len(basename) > 20 {
			basename = basename[:20]
		}

		finalName := basename + ext
		destPath := filepath.Join(destDir, finalName)

		exec.Command("cp", sourcePath, destPath).Run()

		if isURL {
			os.Remove(sourcePath)
			fmt.Printf("Downloaded: %s\n", finalName)
		} else {
			fmt.Printf("Copied: %s\n", finalName)
		}

		lastInstalled = destPath
	}

	if lastInstalled != "" {
		exec.Command("hoopoo", "theme", "bg", "set", lastInstalled).Run()
	}
}

func detectImageExtension(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()

	header := make([]byte, 12)
	if _, err := file.Read(header); err != nil {
		return ""
	}

	if len(header) >= 2 && header[0] == 0xFF && header[1] == 0xD8 {
		return ".jpg"
	}

	if len(header) >= 8 && string(header[:8]) == "\x89PNG\r\n\x1a\n" {
		return ".png"
	}

	if len(header) >= 12 && string(header[8:12]) == "WEBP" {
		return ".webp"
	}

	if len(header) >= 12 && string(header[4:12]) == "ftypavif" {
		return ".avif"
	}

	if len(header) >= 6 && (string(header[:6]) == "GIF87a" || string(header[:6]) == "GIF89a") {
		return ".gif"
	}

	if len(header) >= 2 && header[0] == 'B' && header[1] == 'M' {
		return ".bmp"
	}

	return ""
}
