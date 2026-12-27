// hoopoo:summary=Generate themed config files from Hoopoo templates.
// hoopoo:args=
// hoopoo:examples=hoopoo theme set templates
// hoopoo:hidden=true

package cmd_theme_set_templates

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	templatesDir := filepath.Join(paths.Hoopoo(), "default/themed")
	userTemplatesDir := filepath.Join(paths.UserConfig(), "hoopoo/themed")
	nextThemeDir := filepath.Join(paths.UserConfig(), "hoopoo/current/next-theme")
	colorsFile := filepath.Join(nextThemeDir, "colors.toml")

	if _, err := os.Stat(colorsFile); os.IsNotExist(err) {
		return
	}

	colors, err := parseColors(colorsFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error parsing colors.toml: %v\n", err)
		os.Exit(1)
	}

	replacements := buildReplacements(colors)

	var templates []string
	if entries, err := os.ReadDir(userTemplatesDir); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".tpl") {
				templates = append(templates, filepath.Join(userTemplatesDir, entry.Name()))
			}
		}
	}

	if entries, err := os.ReadDir(templatesDir); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".tpl") {
				templates = append(templates, filepath.Join(templatesDir, entry.Name()))
			}
		}
	}

	for _, tpl := range templates {
		filename := strings.TrimSuffix(filepath.Base(tpl), ".tpl")
		outputPath := filepath.Join(nextThemeDir, filename)

		if _, err := os.Stat(outputPath); err == nil {
			continue
		}

		if err := processTemplate(tpl, outputPath, replacements); err != nil {
			fmt.Fprintf(os.Stderr, "error processing %s: %v\n", tpl, err)
			os.Exit(1)
		}
	}
}

func parseColors(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	colors := make(map[string]string)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		key = strings.Trim(key, `"' `)

		value := strings.TrimSpace(parts[1])
		if idx := strings.Index(value, `"`); idx != -1 {
			endIdx := strings.Index(value[idx+1:], `"`)
			if endIdx != -1 {
				value = value[idx+1 : idx+1+endIdx]
			}
		} else if idx := strings.Index(value, `'`); idx != -1 {
			endIdx := strings.Index(value[idx+1:], `'`)
			if endIdx != -1 {
				value = value[idx+1 : idx+1+endIdx]
			}
		}

		colors[key] = value
	}

	return colors, scanner.Err()
}

func buildReplacements(colors map[string]string) map[string]string {
	replacements := make(map[string]string)

	for key, value := range colors {
		replacements["{{ "+key+" }}"] = value

		if strings.HasPrefix(value, "#") {
			replacements["{{ "+key+"_strip }}"] = strings.TrimPrefix(value, "#")
			if rgb := hexToRGB(value); rgb != "" {
				replacements["{{ "+key+"_rgb }}"] = rgb
			}
		} else {
			replacements["{{ "+key+"_strip }}"] = value
		}
	}

	return replacements
}

func hexToRGB(hex string) string {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) != 6 {
		return ""
	}

	r, err1 := strconv.ParseInt(hex[0:2], 16, 64)
	g, err2 := strconv.ParseInt(hex[2:4], 16, 64)
	b, err3 := strconv.ParseInt(hex[4:6], 16, 64)

	if err1 != nil || err2 != nil || err3 != nil {
		return ""
	}

	return fmt.Sprintf("%d,%d,%d", r, g, b)
}

func processTemplate(templatePath, outputPath string, replacements map[string]string) error {
	content, err := os.ReadFile(templatePath)
	if err != nil {
		return err
	}

	output := string(content)
	
	pattern := regexp.MustCompile(`\{\{[^}]+\}\}`)
	output = pattern.ReplaceAllStringFunc(output, func(match string) string {
		if replacement, ok := replacements[match]; ok {
			return replacement
		}
		return match
	})

	return os.WriteFile(outputPath, []byte(output), 0644)
}
