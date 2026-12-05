// Font detection and management

package font

import (
  "fmt"
  "os"
  "os/exec"
  "path/filepath"
  "strings"

  "hoopoo/pkg/system/paths"
  "hoopoo/pkg/system/process"
)

// StateFile returns the path to the font state file
func StateFile() string {
  return filepath.Join(paths.State(), "font")
}

// Current returns the currently configured monospace font
func Current() string {
  content, err := os.ReadFile(StateFile())
  if err != nil {
    // Fallback: try to detect from waybar if state file doesn't exist
    return detectFromWaybar()
  }
  return strings.TrimSpace(string(content))
}

// detectFromWaybar reads font from waybar config (fallback only)
func detectFromWaybar() string {
  waybarStyle := filepath.Join(paths.UserConfig(), "waybar", "style.css")
  content, err := os.ReadFile(waybarStyle)
  if err != nil {
    return ""
  }
  
  // Simple extraction: font-family: 'Font Name';
  lines := strings.Split(string(content), "\n")
  for _, line := range lines {
    if strings.Contains(line, "font-family:") {
      // Extract between quotes or after colon
      line = strings.TrimSpace(line)
      if idx := strings.Index(line, "'"); idx != -1 {
        end := strings.Index(line[idx+1:], "'")
        if end != -1 {
          return line[idx+1 : idx+1+end]
        }
      }
    }
  }
  return ""
}

// List returns all available monospace fonts
func List() ([]string, error) {
  cmd := exec.Command("fc-list", ":spacing=100", "-f", "%{family[0]}\n")
  output, err := cmd.Output()
  if err != nil {
    return nil, err
  }
  
  lines := strings.Split(string(output), "\n")
  var fonts []string
  seen := make(map[string]bool)
  
  for _, line := range lines {
    line = strings.TrimSpace(line)
    if line == "" || seen[line] {
      continue
    }
    
    // Skip emoji/special fonts
    lower := strings.ToLower(line)
    if strings.Contains(lower, "emoji") ||
       strings.Contains(lower, "signwriting") ||
       strings.Contains(lower, "hoopoo") {
      continue
    }
    
    fonts = append(fonts, line)
    seen[line] = true
  }
  
  return fonts, nil
}

// Set changes the system monospace font and updates all config files
func Set(fontName string) error {
  if fontName == "" {
    return fmt.Errorf("font name cannot be empty")
  }

  // Verify font exists
  cmd := exec.Command("fc-list")
  output, err := cmd.Output()
  if err != nil {
    return fmt.Errorf("failed to list fonts: %w", err)
  }
  
  if !strings.Contains(strings.ToLower(string(output)), strings.ToLower(fontName)) {
    return fmt.Errorf("font '%s' not found", fontName)
  }

  // Write to state file (source of truth)
  stateFile := StateFile()
  if err := os.MkdirAll(filepath.Dir(stateFile), 0755); err != nil {
    return fmt.Errorf("failed to create state directory: %w", err)
  }
  if err := os.WriteFile(stateFile, []byte(fontName+"\n"), 0644); err != nil {
    return fmt.Errorf("failed to write state file: %w", err)
  }

  // Update config files
  updateAlacritty(fontName)
  updateKitty(fontName)
  updateGhostty(fontName)
  updateFoot(fontName)
  updateHyprlock(fontName)
  updateWaybar(fontName)
  updateSwayosd(fontName)
  updateFontconfig(fontName)
  
  // Update GUI editors
  updateVSCode(fontName)
  updateZed(fontName)

  return nil
}

// updateAlacritty updates alacritty config
func updateAlacritty(fontName string) {
  configPath := filepath.Join(paths.UserConfig(), "alacritty", "alacritty.toml")
  content, err := os.ReadFile(configPath)
  if err != nil {
    return
  }

  // Use regex to replace font family in inline table syntax
  // Matches: { family = "anything", style = "anything" }
  // Replaces only the family value, keeps the style
  updated := string(content)
  
  // Replace all occurrences: family = "old font" → family = "new font"
  // This works for inline tables: { family = "...", style = "..." }
  lines := strings.Split(updated, "\n")
  for i, line := range lines {
    if strings.Contains(line, `family = "`) {
      // Extract the part before family, the style part, and reconstruct
      beforeFamily := line[:strings.Index(line, `family = "`)]
      afterFamily := line[strings.Index(line, `family = "`)+len(`family = "`):]
      
      // Find the closing quote of the family value
      endQuote := strings.Index(afterFamily, `"`)
      if endQuote != -1 {
        // Keep everything after the closing quote (style and rest)
        lines[i] = beforeFamily + `family = "` + fontName + `"` + afterFamily[endQuote+1:]
      }
    }
  }
  
  os.WriteFile(configPath, []byte(strings.Join(lines, "\n")), 0644)
}

// updateKitty updates kitty config and reloads
func updateKitty(fontName string) {
  configPath := filepath.Join(paths.UserConfig(), "kitty", "kitty.conf")
  if content, err := os.ReadFile(configPath); err == nil {
    lines := strings.Split(string(content), "\n")
    for i, line := range lines {
      if strings.HasPrefix(strings.TrimSpace(line), "font_family ") {
        lines[i] = "font_family " + fontName
      }
    }
    os.WriteFile(configPath, []byte(strings.Join(lines, "\n")), 0644)
    process.SendSignal("USR1", "kitty")
  }
}

// updateGhostty updates ghostty config
func updateGhostty(fontName string) {
  configPath := filepath.Join(paths.UserConfig(), "ghostty", "config")
  if content, err := os.ReadFile(configPath); err == nil {
    lines := strings.Split(string(content), "\n")
    for i, line := range lines {
      if strings.Contains(line, `font-family = "`) {
        lines[i] = `font-family = "` + fontName + `"`
      }
    }
    os.WriteFile(configPath, []byte(strings.Join(lines, "\n")), 0644)
  }
}

// updateFoot updates foot config
func updateFoot(fontName string) {
  configPath := filepath.Join(paths.UserConfig(), "foot", "foot.ini")
  if content, err := os.ReadFile(configPath); err == nil {
    lines := strings.Split(string(content), "\n")
    currentSize := "11" // default
    
    // Extract current size
    for _, line := range lines {
      if strings.HasPrefix(strings.TrimSpace(line), "font=") {
        if idx := strings.Index(line, ":size="); idx != -1 {
          sizeStr := line[idx+6:]
          if end := strings.IndexAny(sizeStr, " \t\n"); end != -1 {
            currentSize = sizeStr[:end]
          } else {
            currentSize = sizeStr
          }
        }
      }
    }
    
    // Update font line
    for i, line := range lines {
      if strings.HasPrefix(strings.TrimSpace(line), "font=") {
        lines[i] = "font=" + fontName + ":size=" + currentSize
      }
    }
    os.WriteFile(configPath, []byte(strings.Join(lines, "\n")), 0644)
  }
}

// updateHyprlock updates hyprlock config
func updateHyprlock(fontName string) {
  configPath := filepath.Join(paths.UserConfig(), "hypr", "hyprlock.conf")
  if content, err := os.ReadFile(configPath); err == nil {
    lines := strings.Split(string(content), "\n")
    for i, line := range lines {
      if strings.Contains(line, "font_family =") {
        lines[i] = "    font_family = " + fontName
      }
    }
    os.WriteFile(configPath, []byte(strings.Join(lines, "\n")), 0644)
  }
}

// updateWaybar updates waybar style.css
func updateWaybar(fontName string) {
  configPath := filepath.Join(paths.UserConfig(), "waybar", "style.css")
  if content, err := os.ReadFile(configPath); err == nil {
    lines := strings.Split(string(content), "\n")
    for i, line := range lines {
      if strings.Contains(line, "font-family:") {
        lines[i] = "  font-family: '" + fontName + "';"
      }
    }
    os.WriteFile(configPath, []byte(strings.Join(lines, "\n")), 0644)
  }
}

// updateSwayosd updates swayosd style.css
func updateSwayosd(fontName string) {
  configPath := filepath.Join(paths.UserConfig(), "swayosd", "style.css")
  if content, err := os.ReadFile(configPath); err == nil {
    lines := strings.Split(string(content), "\n")
    for i, line := range lines {
      if strings.Contains(line, "font-family:") {
        lines[i] = "  font-family: '" + fontName + "';"
      }
    }
    os.WriteFile(configPath, []byte(strings.Join(lines, "\n")), 0644)
  }
}

// updateFontconfig updates fontconfig XML
func updateFontconfig(fontName string) {
  exec.Command("xmlstarlet", "ed", "-L",
    "-u", "//match[@target=\"pattern\"][test/string=\"monospace\"]/edit[@name=\"family\"]/string",
    "-v", fontName,
    filepath.Join(paths.UserConfig(), "fontconfig", "fonts.conf")).Run()
}

// updateVSCode updates VSCode settings.json
func updateVSCode(fontName string) {
  updateJSONFont(filepath.Join(paths.UserConfig(), "Code", "User", "settings.json"), "editor.fontFamily", fontName)
  updateJSONFont(filepath.Join(paths.UserConfig(), "Code - OSS", "User", "settings.json"), "editor.fontFamily", fontName)
  updateJSONFont(filepath.Join(paths.UserConfig(), "Code - Insiders", "User", "settings.json"), "editor.fontFamily", fontName)
  updateJSONFont(filepath.Join(paths.UserConfig(), "VSCodium", "User", "settings.json"), "editor.fontFamily", fontName)
  updateJSONFont(filepath.Join(paths.UserConfig(), "Cursor", "User", "settings.json"), "editor.fontFamily", fontName)
}

// updateZed updates Zed settings.json
func updateZed(fontName string) {
  configPath := filepath.Join(paths.UserConfig(), "zed", "settings.json")
  updateJSONFont(configPath, "buffer_font_family", fontName)
  updateJSONFont(configPath, "ui_font_family", fontName)
}

// updateJSONFont updates a JSON config file with a font setting
func updateJSONFont(configPath, key, fontName string) {
  content, err := os.ReadFile(configPath)
  if err != nil {
    // Config doesn't exist yet, skip
    return
  }

  lines := strings.Split(string(content), "\n")
  found := false

  // Try to update existing key
  for i, line := range lines {
    trimmed := strings.TrimSpace(line)
    if strings.HasPrefix(trimmed, `"`+key+`":`) {
      // Update existing line
      lines[i] = strings.Replace(line, trimmed, `"`+key+`": "`+fontName+`",`, 1)
      found = true
      break
    }
  }

  // If key not found, add it before the closing brace
  if !found {
    for i := len(lines) - 1; i >= 0; i-- {
      trimmed := strings.TrimSpace(lines[i])
      if trimmed == "}" {
        // Check if previous line needs a comma
        prevIdx := i - 1
        for prevIdx >= 0 && strings.TrimSpace(lines[prevIdx]) == "" {
          prevIdx--
        }
        if prevIdx >= 0 {
          prevLine := strings.TrimSpace(lines[prevIdx])
          if prevLine != "" && prevLine != "{" && !strings.HasSuffix(prevLine, ",") {
            lines[prevIdx] = lines[prevIdx] + ","
          }
        }
        
        // Add new key with proper indentation
        indent := "  "
        newLine := indent + `"` + key + `": "` + fontName + `"`
        lines = append(lines[:i], append([]string{newLine}, lines[i:]...)...)
        break
      }
    }
  }

  os.WriteFile(configPath, []byte(strings.Join(lines, "\n")), 0644)
}
