package cmd_tui_install

// hoopoo:summary=Create a desktop launcher for a terminal UI app.
// hoopoo:args=[name command window-style icon-url]

import (
  "fmt"
  "io"
  "net/http"
  "os"
  "os/exec"
  "path/filepath"
  "regexp"
  "strings"
  "time"
)

func slugify(s string) string {
  s = strings.ToLower(s)
  re := regexp.MustCompile(`[^a-z0-9]+`)
  s = re.ReplaceAllString(s, "-")
  return strings.Trim(s, "-")
}

func downloadIcon(url, destPath string) error {
  client := &http.Client{Timeout: 8 * time.Second}
  resp, err := client.Get(url)
  if err != nil {
    return err
  }
  defer resp.Body.Close()

  if resp.StatusCode != 200 {
    return fmt.Errorf("HTTP %d", resp.StatusCode)
  }

  out, err := os.Create(destPath)
  if err != nil {
    return err
  }
  defer out.Close()

  _, err = io.Copy(out, resp.Body)
  return err
}

func Run(argv []string) {
  desktopDir := filepath.Join(os.Getenv("HOME"), ".local/share/applications")
  iconDir := filepath.Join(os.Getenv("HOME"), ".local/share/icons/hicolor/512x512@2/apps")

  var appName, appExec, windowStyle, iconURL string
  interactive := false

  if (len(argv)+1) != 5 {
    interactive = true
    fmt.Println("\033[32mLet's create a TUI shortcut you can start with the app launcher.\n\033[0m")

    // Get app name
    nameCmd := exec.Command("gum", "input", "--prompt", "Name> ", "--placeholder", "My TUI")
    nameCmd.Stdin = os.Stdin
    nameCmd.Stderr = os.Stderr
    nameOutput, err := nameCmd.Output()
    if err != nil {
      os.Exit(0)
    }
    appName = strings.TrimSpace(string(nameOutput))

    // Get launch command
    execCmd := exec.Command("gum", "input", "--prompt", "Launch Command> ", "--placeholder", "lazydocker or bash -c 'dust; read -n 1 -s'")
    execCmd.Stdin = os.Stdin
    execCmd.Stderr = os.Stderr
    execOutput, err := execCmd.Output()
    if err != nil {
      os.Exit(0)
    }
    appExec = strings.TrimSpace(string(execOutput))

    // Get window style
    styleCmd := exec.Command("gum", "choose", "--header", "Window style", "float", "tile")
    styleCmd.Stdin = os.Stdin
    styleCmd.Stderr = os.Stderr
    styleOutput, err := styleCmd.Output()
    if err != nil {
      os.Exit(0)
    }
    windowStyle = strings.TrimSpace(string(styleOutput))

    // Get icon URL
    iconCmd := exec.Command("gum", "input", "--prompt", "Icon URL> ", "--placeholder", "See https://dashboardicons.com")
    iconCmd.Stdin = os.Stdin
    iconCmd.Stderr = os.Stderr
    iconOutput, err := iconCmd.Output()
    if err != nil {
      os.Exit(0)
    }
    iconURL = strings.TrimSpace(string(iconOutput))
  } else {
    appName = argv[0]
    appExec = argv[1]
    windowStyle = argv[2]
    iconURL = argv[3]
  }

  if appName == "" || appExec == "" || iconURL == "" {
    fmt.Fprintln(os.Stderr, "You must set app name, command, and icon URL!")
    os.Exit(1)
  }

  // Create app ID
  appSlug := slugify(appName)
  var appID string
  if windowStyle == "float" {
    appID = "org.hoopoo." + appSlug
  } else {
    appID = "org.hoopoo." + appSlug + ".tile"
  }

  // Setup icon
  os.MkdirAll(iconDir, 0755)
  os.MkdirAll(desktopDir, 0755)

  iconPath := filepath.Join(iconDir, appID+".png")

  if strings.HasPrefix(iconURL, "http://") || strings.HasPrefix(iconURL, "https://") {
    if err := downloadIcon(iconURL, iconPath); err != nil {
      fmt.Fprintf(os.Stderr, "Error: Failed to download icon: %v\n", err)
      os.Exit(1)
    }
  } else {
    // Copy local file
    srcData, err := os.ReadFile(iconURL)
    if err != nil {
      fmt.Fprintf(os.Stderr, "Error: Failed to read icon file: %v\n", err)
      os.Exit(1)
    }
    if err := os.WriteFile(iconPath, srcData, 0644); err != nil {
      fmt.Fprintf(os.Stderr, "Error: Failed to copy icon: %v\n", err)
      os.Exit(1)
    }
  }

  // Create desktop file
  desktopFile := filepath.Join(desktopDir, appID+".desktop")
  content := fmt.Sprintf(`[Desktop Entry]
Version=1.0
Name=%s
Comment=%s
Exec=hoopoo launch tui --app-id=%s --title="%s" %s
Terminal=false
Type=Application
Icon=%s
StartupNotify=true
`, appName, appName, appID, appName, appExec, appID)

  if err := os.WriteFile(desktopFile, []byte(content), 0644); err != nil {
    fmt.Fprintf(os.Stderr, "Error writing desktop file: %v\n", err)
    os.Exit(1)
  }

  // Update desktop database
  exec.Command("update-desktop-database", desktopDir).Run()
  exec.Command("gtk-update-icon-cache", "-f", "-t", filepath.Join(os.Getenv("HOME"), ".local/share/icons/hicolor")).Run()

  if interactive {
    fmt.Printf("You can now find %s using the app launcher (SUPER + SPACE)\n\n", appName)
  }
}
