// hoopoo:summary=Check the update log for known failure conditions.

package cmd_update_analyze_logs

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const updateLog = "/tmp/hoopoo-update.log"

func Run(argv []string) {
	// Open the update log
	file, err := os.Open(updateLog)
	if err != nil {
		return // no log file, nothing to check
	}
	defer file.Close()

	// Read the log line by line
	var foundInitcpioStart bool
	var foundInitcpioSuccess bool

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		if strings.Contains(line, "Updating linux initcpios") {
			foundInitcpioStart = true
		}
		if strings.Contains(line, "Initcpio image generation successful") {
			foundInitcpioSuccess = true
		}
	}

	// Check for initramfs generation failure
	if foundInitcpioStart && !foundInitcpioSuccess {
		fmt.Println("\033[31mError: Initramfs generation may have failed. Review logs before restart.\033[0m")
		fmt.Println()
	}
}
