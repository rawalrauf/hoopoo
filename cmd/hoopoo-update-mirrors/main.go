package main

// hoopoo:summary=Update pacman mirror list with fastest mirrors.
// hoopoo:requires-sudo=true

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	fmt.Println("Updating mirror list...")

	country := detectCountry()
	if country != "" {
		fmt.Printf("Detected country: %s\n", country)
		if tryLocalMirrors(country) {
			fmt.Println("✓ Updated with local mirrors")
			return
		}
		fmt.Println("Local mirrors insufficient, trying global fastest...")
	} else {
		fmt.Println("Could not detect country, using global fastest...")
	}

	if tryGlobalMirrors() {
		fmt.Println("✓ Updated with global fastest mirrors")
		return
	}

	fmt.Fprintf(os.Stderr, "error: failed to update mirrors\n")
	os.Exit(1)
}

func detectCountry() string {
	cmd := exec.Command("timedatectl", "show", "--property=Timezone", "--value")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	timezone := strings.TrimSpace(string(output))
	return timezoneToCountry(timezone)
}

func timezoneToCountry(timezone string) string {
	parts := strings.Split(timezone, "/")
	if len(parts) < 2 {
		return ""
	}

	region := parts[0]
	city := parts[1]

	countryMap := map[string]string{
		"America/New_York":      "United States",
		"America/Los_Angeles":   "United States",
		"America/Chicago":       "United States",
		"America/Denver":        "United States",
		"America/Toronto":       "Canada",
		"America/Vancouver":     "Canada",
		"America/Mexico_City":   "Mexico",
		"America/Sao_Paulo":     "Brazil",
		"America/Buenos_Aires":  "Argentina",
		"Europe/London":         "United Kingdom",
		"Europe/Paris":          "France",
		"Europe/Berlin":         "Germany",
		"Europe/Madrid":         "Spain",
		"Europe/Rome":           "Italy",
		"Europe/Amsterdam":      "Netherlands",
		"Europe/Brussels":       "Belgium",
		"Europe/Vienna":         "Austria",
		"Europe/Zurich":         "Switzerland",
		"Europe/Stockholm":      "Sweden",
		"Europe/Oslo":           "Norway",
		"Europe/Copenhagen":     "Denmark",
		"Europe/Helsinki":       "Finland",
		"Europe/Warsaw":         "Poland",
		"Europe/Prague":         "Czechia",
		"Europe/Budapest":       "Hungary",
		"Europe/Bucharest":      "Romania",
		"Europe/Athens":         "Greece",
		"Europe/Istanbul":       "Turkey",
		"Europe/Moscow":         "Russia",
		"Asia/Tokyo":            "Japan",
		"Asia/Shanghai":         "China",
		"Asia/Hong_Kong":        "Hong Kong",
		"Asia/Singapore":        "Singapore",
		"Asia/Seoul":            "South Korea",
		"Asia/Bangkok":          "Thailand",
		"Asia/Jakarta":          "Indonesia",
		"Asia/Manila":           "Philippines",
		"Asia/Kolkata":          "India",
		"Asia/Mumbai":           "India",
		"Asia/Delhi":            "India",
		"Asia/Karachi":          "Pakistan",
		"Asia/Dhaka":            "Bangladesh",
		"Asia/Dubai":            "United Arab Emirates",
		"Asia/Tehran":           "Iran",
		"Asia/Tel_Aviv":         "Israel",
		"Australia/Sydney":      "Australia",
		"Australia/Melbourne":   "Australia",
		"Australia/Brisbane":    "Australia",
		"Australia/Perth":       "Australia",
		"Pacific/Auckland":      "New Zealand",
		"Africa/Johannesburg":   "South Africa",
		"Africa/Cairo":          "Egypt",
		"Africa/Nairobi":        "Kenya",
	}

	if country, ok := countryMap[timezone]; ok {
		return country
	}

	regionCountryMap := map[string]string{
		"America": "United States",
		"Europe":  "Germany",
		"Asia":    "Singapore",
		"Pacific": "Australia",
		"Africa":  "South Africa",
	}

	if country, ok := regionCountryMap[region]; ok {
		return country
	}

	_ = city
	return ""
}

func tryLocalMirrors(country string) bool {
	cmd := exec.Command(
		"reflector",
		"--country", country,
		"--age", "24",
		"--protocol", "https",
		"--sort", "rate",
		"--latest", "10",
		"--save", "/etc/pacman.d/mirrorlist",
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return false
	}

	mirrorCount, _ := countMirrors("/etc/pacman.d/mirrorlist")
	return mirrorCount >= 5
}

func tryGlobalMirrors() bool {
	cmd := exec.Command(
		"reflector",
		"--age", "24",
		"--protocol", "https",
		"--sort", "rate",
		"--latest", "10",
		"--save", "/etc/pacman.d/mirrorlist",
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run() == nil
}

func countMirrors(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}

	count := 0
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "Server = ") {
			count++
		}
	}

	return count, nil
}
