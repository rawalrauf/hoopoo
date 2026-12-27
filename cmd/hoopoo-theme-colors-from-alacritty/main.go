// hoopoo:summary=Generate a theme's colors.toml from its alacritty.toml palette.
// hoopoo:args=<theme-dir>
// hoopoo:examples=hoopoo theme colors from alacritty ~/.config/hoopoo/themes/my-theme
// hoopoo:hidden=true

package cmd_theme_colors_from_alacritty

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var colorNames = []string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"}

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo theme colors from alacritty <theme-dir>")
		os.Exit(1)
	}

	themeDir := argv[0]
	colorsOutput := filepath.Join(themeDir, "colors.toml")
	alacrittyFile := filepath.Join(themeDir, "alacritty.toml")

	if _, err := os.Stat(colorsOutput); err == nil {
		os.Exit(0)
	}

	if _, err := os.Stat(alacrittyFile); os.IsNotExist(err) {
		os.Exit(0)
	}

	content, err := os.ReadFile(alacrittyFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading alacritty.toml: %v\n", err)
		os.Exit(1)
	}

	colors := parseAlacrittyColors(string(content))

	for i := 0; i < 8; i++ {
		if colors[i] == "" {
			fmt.Fprintf(os.Stderr, "Warning: Cannot extract all normal colors from %s, skipping generation\n", alacrittyFile)
			os.Exit(0)
		}
	}

	for i := 8; i < 16; i++ {
		if colors[i] == "" {
			colors[i] = colors[i-8]
		}
	}

	if colors[16] == "" {
		colors[16] = colors[0]
	}
	if colors[17] == "" {
		colors[17] = colors[7]
	}
	if colors[18] == "" {
		colors[18] = colors[17]
	}
	if colors[19] == "" {
		colors[19] = colors[17]
	}
	if colors[20] == "" {
		colors[20] = colors[16]
	}

	accent := colors[4]

	output := fmt.Sprintf(`accent = "%s"
cursor = "%s"
foreground = "%s"
background = "%s"
selection_foreground = "%s"
selection_background = "%s"

color0 = "%s"
color1 = "%s"
color2 = "%s"
color3 = "%s"
color4 = "%s"
color5 = "%s"
color6 = "%s"
color7 = "%s"
color8 = "%s"
color9 = "%s"
color10 = "%s"
color11 = "%s"
color12 = "%s"
color13 = "%s"
color14 = "%s"
color15 = "%s"
`,
		accent, colors[18], colors[17], colors[16], colors[20], colors[19],
		colors[0], colors[1], colors[2], colors[3], colors[4], colors[5], colors[6], colors[7],
		colors[8], colors[9], colors[10], colors[11], colors[12], colors[13], colors[14], colors[15])

	if err := os.WriteFile(colorsOutput, []byte(output), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "error writing colors.toml: %v\n", err)
		os.Exit(1)
	}
}

func parseAlacrittyColors(content string) [21]string {
	var colors [21]string
	
	scanner := bufio.NewScanner(strings.NewReader(content))
	currentSection := ""
	
	for scanner.Scan() {
		line := scanner.Text()
		line = stripComment(line)
		line = strings.TrimSpace(line)
		
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			currentSection = strings.Trim(line, "[]")
			continue
		}

		if !strings.Contains(line, "=") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		value = strings.Trim(value, `"'`)
		value = normalizeHex(value)

		if value == "" {
			continue
		}

		for i, name := range colorNames {
			if currentSection == "colors.normal" && key == name {
				colors[i] = value
			}
			if currentSection == "colors.bright" && key == name {
				colors[i+8] = value
			}
		}

		if currentSection == "colors" {
			for i, name := range colorNames {
				if key == "normal."+name {
					colors[i] = value
				}
				if key == "bright."+name {
					colors[i+8] = value
				}
			}
		}

		if currentSection == "colors.primary" || currentSection == "colors" {
			if key == "background" || key == "primary.background" {
				colors[16] = value
			}
			if key == "foreground" || key == "primary.foreground" {
				colors[17] = value
			}
		}

		if currentSection == "colors.cursor" || currentSection == "colors" {
			if key == "cursor" || key == "cursor.cursor" {
				colors[18] = value
			}
		}

		if currentSection == "colors.selection" || currentSection == "colors" {
			if key == "background" || key == "selection.background" {
				colors[19] = value
			}
			if key == "text" || key == "selection.text" {
				colors[20] = value
			}
		}
	}

	return colors
}

func stripComment(line string) string {
	inSingle := false
	inDouble := false
	prev := ' '
	
	for i, ch := range line {
		if ch == '"' && !inSingle && prev != '\\' {
			inDouble = !inDouble
		} else if ch == '\'' && !inDouble {
			inSingle = !inSingle
		}
		
		if ch == '#' && !inSingle && !inDouble {
			return line[:i]
		}
		
		prev = ch
	}
	
	return line
}

func normalizeHex(color string) string {
	color = strings.TrimPrefix(color, "0x")
	color = strings.TrimPrefix(color, "0X")
	color = strings.TrimPrefix(color, "#")
	color = strings.ToLower(color)
	
	hexPattern := regexp.MustCompile(`^[0-9a-f]{6}$`)
	if hexPattern.MatchString(color) {
		return "#" + color
	}
	
	return ""
}
