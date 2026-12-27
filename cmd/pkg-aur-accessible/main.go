// hoopoo:summary=Returns true if the AUR is up and available.

package cmd_pkg_aur_accessible

import (
	"net/http"
	"os"
	"time"
)

func Run(argv []string) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequest("GET", "https://aur.archlinux.org/rpc/?v=5&type=info&arg=base", nil)
	if err != nil {
		os.Exit(1)
	}

	req.Header.Set("User-Agent", "hoopoo-update")

	for attempt := 0; attempt < 3; attempt++ {
		resp, err := client.Do(req)
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			os.Exit(0)
		}
		if resp != nil {
			resp.Body.Close()
		}
		time.Sleep(3 * time.Second)
	}

	os.Exit(1)
}
