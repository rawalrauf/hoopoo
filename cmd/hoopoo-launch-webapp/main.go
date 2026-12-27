// hoopoo:summary=Launch a URL as a web app in the default supported browser
// hoopoo:args=<url>

package cmd_launch_webapp

import (
  "fmt"
  "os"
  "os/exec"
  "syscall"

  "hoopoo/pkg/browser"
)

func Run(argv []string) {
  if (len(argv)+1) < 2 {
    fmt.Fprintln(os.Stderr, "Usage: hoopoo launch webapp <url>")
    os.Exit(1)
  }

  // Get default browser
  defaultBrowser, err := browser.GetDefault()
  if err != nil {
    os.Exit(1)
  }

  // If not Chromium-based, find one that is
  browserDesktopFile := defaultBrowser
  if !browser.IsChromiumBased(defaultBrowser) {
    chromiumBrowser, err := browser.FindChromiumBased()
    if err != nil {
      os.Exit(1)
    }
    browserDesktopFile = chromiumBrowser
  }

  // Get browser executable
  browserBin, err := browser.GetExecutable(browserDesktopFile)
  if err != nil {
    os.Exit(1)
  }

  // Launch webapp
  args := []string{fmt.Sprintf("--app=%s", argv[0])}
  args = append(args, argv[1:]...)

  cmd := exec.Command(browserBin, args...)
  cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
  cmd.Start()
}
