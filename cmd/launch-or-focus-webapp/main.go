// hoopoo:summary=Construct app-id and launch or focus a web app in Niri
// hoopoo:args=<url> [flags...]

package cmd_launch_or_focus_webapp

import (
  "fmt"
  "os"
  "os/exec"
  "regexp"
  "strings"
  "syscall"

  "hoopoo/pkg/browser"
  "hoopoo/pkg/niri"
)

func Run(argv []string) {
  if (len(argv)+1) < 2 {
    fmt.Fprintln(os.Stderr, "Usage: hoopoo launch or focus webapp <url> [flags...]")
    os.Exit(1)
  }

  url := argv[0]

  // Extract clean domain
  cleanDomain := browser.ExtractDomain(url)

  // Check if window for this domain is already running
  var runningAppID string
  windows, err := niri.GetWindows()
  if err == nil {
    // Match pattern: *-<domain>__-Default
    pattern := regexp.MustCompile(fmt.Sprintf(`^.*-%s__-Default$`, regexp.QuoteMeta(cleanDomain)))
    for _, win := range windows {
      if pattern.MatchString(win.AppID) {
        runningAppID = win.AppID
        break
      }
    }
  }

  var appID string
  if runningAppID != "" {
    appID = runningAppID
  } else {
    // Determine browser prefix
    defaultBrowser, _ := browser.GetDefault()
    prefix := browser.GetBrowserPrefix(defaultBrowser)
    appID = browser.BuildWebAppID(prefix, cleanDomain)
  }

  // Build launch command
  launchArgs := []string{"hoopoo", "launch", "webapp"}
  launchArgs = append(launchArgs, argv...)
  launchCommand := strings.Join(launchArgs, " ")

  // Call hoopoo launch or focus
  finalCmd := exec.Command(
    "hoopoo",
    "launch",
    "or",
    "focus",
    appID,
    launchCommand,
  )

  finalCmd.Stdin = os.Stdin
  finalCmd.Stdout = os.Stdout
  finalCmd.Stderr = os.Stderr
  finalCmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

  finalCmd.Run()
}
