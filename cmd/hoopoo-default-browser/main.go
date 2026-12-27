// hoopoo:summary=Set the default browser for Hoopoo and XDG handlers
// hoopoo:args=[chromium|chrome|brave|brave-origin|edge|firefox|zen|vivaldi]
// hoopoo:examples=hoopoo default browser firefox | hoopoo default browser brave

package cmd_default_browser

import (
	"fmt"
	"os"

	"hoopoo/pkg/browser"
)

func Run(argv []string) {
	// Get current browser
	if (len(argv)+1) == 1 {
		fmt.Println(browser.GetDefaultName())
		return
	}

	// Set browser
	browserName := argv[0]
	if _, ok := browser.SupportedBrowsers[browserName]; !ok {
		fmt.Fprintf(os.Stderr, "Usage: hoopoo default browser <chromium|chrome|brave|brave-origin|edge|firefox|zen|vivaldi>\n")
		os.Exit(1)
	}

	browser.SetDefault(browserName)
}
