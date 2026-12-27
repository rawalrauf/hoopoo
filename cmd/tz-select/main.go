// hoopoo:summary=Select and set the system timezone.
// hoopoo:requires-sudo=true

package cmd_tz_select

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func Run(argv []string) {
	timezones := getTimezones()
	if len(timezones) == 0 {
		fmt.Fprintln(os.Stderr, "Failed to get timezone list")
		os.Exit(1)
	}

	timezone := selectTimezone(timezones)
	if timezone == "" {
		os.Exit(0)
	}

	setTimezone(timezone)
	fmt.Printf("Timezone is now set to %s\n", timezone)

	exec.Command("hoopoo", "restart", "waybar").Run()
}

func getTimezones() []string {
	cmd := exec.Command("timedatectl", "list-timezones")
	out, err := cmd.Output()
	if err != nil {
		return nil
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var timezones []string
	for _, line := range lines {
		if line != "" {
			timezones = append(timezones, line)
		}
	}
	return timezones
}

func selectTimezone(timezones []string) string {
	items := strings.Join(timezones, "\n")
	cmd := exec.Command("gum", "filter", "--height", "20", "--header", "Set timezone")
	cmd.Stdin = strings.NewReader(items)
	cmd.Stderr = os.Stderr

	out, err := cmd.Output()
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(out))
}

func setTimezone(timezone string) {
	cmd := exec.Command("sudo", "timedatectl", "set-timezone", timezone)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()
}
