package cmd_webapp_install

// hoopoo:summary=Create a desktop launcher for a web app.
// hoopoo:args=[name url icon [custom-exec] [mime-types]]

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

  "hoopoo/pkg/browser"
  "hoopoo/pkg/system/paths"
)

func validateURL(url string) bool {
  re := regexp.MustCompile(`^(https?://)?[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}(/.*)?$`)
  return re.MatchString(url)
}

func ensureHTTPS(url string) string {
  re := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
  if re.MatchString(url) {
    return url
  }
  return "https://" + url
}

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
  iconDir := filepath.Join(os.Getenv("HOME"), ".local/share/icons/hicolor/512x512@2/apps")
  appsDir := paths.UserApplications()

  var appName, appURL, iconRef, customExec, mimeTypes string
  interactive := false

  if (len(argv)+1) < 4 {
    // Interactive mode - check for Chromium browser first
    _, err := browser.FindChromiumBased()
    if err != nil {
      fmt.Fprintln(os.Stderr, "Error: No Chromium-based browser found.")
      os.Exit(1)
    }

    interactive = true
    fmt.Println("\033[32mLet's create a new web app you can start with the app launcher.\n\033[0m")

    // Get app name
    nameCmd := exec.Command("gum", "input", "--prompt", "Name> ", "--placeholder", "My favorite web app")
    nameCmd.Stdin = os.Stdin
    nameCmd.Stderr = os.Stderr
    nameOutput, err := nameCmd.Output()
    if err != nil {
      os.Exit(0)
    }
    appName = strings.TrimSpace(string(nameOutput))

    // Get URL with validation
    for {
      urlCmd := exec.Command("gum", "input", "--prompt", "URL> ", "--placeholder", "https://example.com")
      urlCmd.Stdin = os.Stdin
      urlCmd.Stderr = os.Stderr
      urlOutput, err := urlCmd.Output()
      if err != nil {
        os.Exit(0)
      }
      appURL = strings.TrimSpace(string(urlOutput))
      
      if validateURL(appURL) {
        break
      }
      fmt.Println("\033[31mInvalid URL format.\033[0m\n")
    }
    appURL = ensureHTTPS(appURL)

    // Try to download icon from Google favicons
    iconSlug := slugify(appName)
    os.MkdirAll(iconDir, 0755)
    iconPath := filepath.Join(iconDir, iconSlug+".png")
    faviconURL := fmt.Sprintf("https://www.google.com/s2/favicons?domain=%s&sz=128", appURL)
    
    if err := downloadIcon(faviconURL, iconPath); err == nil {
      info, _ := os.Stat(iconPath)
      if info != nil && info.Size() > 0 {
        iconRef = iconSlug + ".png"
      }
    }

    // If icon download failed, ask for manual URL
    if iconRef == "" {
      iconCmd := exec.Command("gum", "input", "--prompt", "Icon URL> ", "--placeholder", "Enter PNG icon URL manually")
      iconCmd.Stdin = os.Stdin
      iconCmd.Stderr = os.Stderr
      iconOutput, err := iconCmd.Output()
      if err != nil {
        os.Exit(0)
      }
      iconRef = strings.TrimSpace(string(iconOutput))
    }
  } else {
    // Non-interactive mode with arguments
    appName = argv[0]
    appURL = argv[1]
    iconRef = argv[2]
    if (len(argv)+1) > 4 {
      customExec = argv[3]
    }
    if (len(argv)+1) > 5 {
      mimeTypes = argv[4]
    }

    if !validateURL(appURL) {
      fmt.Fprintf(os.Stderr, "Error: Invalid URL '%s'\n", appURL)
      os.Exit(1)
    }
    appURL = ensureHTTPS(appURL)
  }

  if appName == "" || appURL == "" {
    fmt.Fprintln(os.Stderr, "You must set app name and app URL!")
    os.Exit(1)
  }

  // Setup icon
  iconSlug := slugify(appName)
  os.MkdirAll(iconDir, 0755)
  os.MkdirAll(appsDir, 0755)

  var iconPath string
  if strings.HasPrefix(iconRef, "http://") || strings.HasPrefix(iconRef, "https://") {
    iconPath = filepath.Join(iconDir, iconSlug+".png")
    if err := downloadIcon(iconRef, iconPath); err != nil {
      fmt.Fprintf(os.Stderr, "Error: Failed to download icon: %v\n", err)
      os.Exit(1)
    }
    info, _ := os.Stat(iconPath)
    if info == nil || info.Size() == 0 {
      fmt.Fprintln(os.Stderr, "Error: Failed to download icon.")
      os.Exit(1)
    }
  } else {
    iconPath = filepath.Join(iconDir, iconRef)
    iconSlug = strings.TrimSuffix(iconRef, ".png")
  }

  // Create main desktop file
  desktopFile := filepath.Join(appsDir, appName+".desktop")
  execLine := customExec
  if execLine == "" {
    execLine = "hoopoo launch webapp " + appURL
  }

  content := fmt.Sprintf(`[Desktop Entry]
Version=1.0
Name=%s
Comment=%s
Exec=%s
Terminal=false
Type=Application
Icon=%s
StartupNotify=true
`, appName, appName, execLine, iconPath)

  if mimeTypes != "" {
    content += "MimeType=" + mimeTypes + "\n"
  }

  if err := os.WriteFile(desktopFile, []byte(content), 0755); err != nil {
    fmt.Fprintf(os.Stderr, "Error writing desktop file: %v\n", err)
    os.Exit(1)
  }

  // Create shadow desktop files for each browser prefix
  appIDBase := browser.URLToAppIDBase(appURL)
  prefixes := []string{"chrome", "brave", "msedge", "opera", "vivaldi", "helium", "thorium"}
  
  shadowContent := fmt.Sprintf(`[Desktop Entry]
Version=1.0
Name=%s
Type=Application
Icon=%s
NoDisplay=true
`, appName, iconSlug)

  for _, prefix := range prefixes {
    shadowFile := filepath.Join(appsDir, prefix+"-"+appIDBase+"-Default.desktop")
    os.WriteFile(shadowFile, []byte(shadowContent), 0644)
  }

  // Update desktop database
  exec.Command("update-desktop-database", appsDir).Run()
  exec.Command("gtk-update-icon-cache", "-f", "-t", filepath.Join(os.Getenv("HOME"), ".local/share/icons/hicolor")).Run()

  if interactive {
    fmt.Printf("You can now find %s using the app launcher (SUPER + SPACE)\n\n", appName)
  }
}
