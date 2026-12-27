// hoopoo:summary=Update pacman mirror list with fastest mirrors.
// hoopoo:requires-sudo=true

package cmd_update_mirrors

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func Run(argv []string) {
	fmt.Println("Updating mirror list...")

	country := getCountry()
	if country != "" {
		fmt.Printf("Trying %s mirrors...\n", country)
		if addCountryMirrors(country) {
			fmt.Println("✓ Mirror list updated")
			syncDatabases()
			return
		}
	}

	fmt.Println("Using worldwide mirrors...")
	writeWorldwideMirrors()
	fmt.Println("Mirror list updated")
	syncDatabases()
}

func getCountry() string {
	cmd := exec.Command("curl", "-s", "--connect-timeout", "3", "--max-time", "5", "https://ifconfig.co/country")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	country := strings.TrimSpace(string(out))
	if country == "" || len(country) > 50 {
		return ""
	}
	return country
}

func addCountryMirrors(country string) bool {
	cmd := exec.Command("sudo", "reflector",
		"--country", country,
		"--age", "24",
		"--protocol", "https",
		"--sort", "score",
		"--latest", "10")
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		return false
	}

	mirrorlist := string(out) + "\n" + worldwideMirrors()

	writeCmd := exec.Command("sudo", "tee", "/etc/pacman.d/mirrorlist")
	writeCmd.Stdin = strings.NewReader(mirrorlist)
	writeCmd.Stdout = nil
	writeCmd.Stderr = os.Stderr

	return writeCmd.Run() == nil
}

func writeWorldwideMirrors() {
	cmd := exec.Command("sudo", "tee", "/etc/pacman.d/mirrorlist")
	cmd.Stdin = strings.NewReader(worldwideMirrors())
	cmd.Stdout = nil
	cmd.Stderr = os.Stderr
	cmd.Run()
}

func worldwideMirrors() string {
	return `## Arch Linux mirrorlist - Worldwide

Server = https://fastly.mirror.pkgbuild.com/$repo/os/$arch
Server = https://geo.mirror.pkgbuild.com/$repo/os/$arch
Server = https://ftpmirror.infania.net/mirror/archlinux/$repo/os/$arch
Server = https://mirror.rackspace.com/archlinux/$repo/os/$arch
`
}

func syncDatabases() {
	fmt.Println("Syncing databases...")
	cmd := exec.Command("sudo", "pacman", "-Sy")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()
	fmt.Println("Databases synced")
}
