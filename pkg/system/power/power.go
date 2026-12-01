// Package power provides system power and session management utilities
package power

import (
	"bufio"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// GetCurrentProfile returns the active power profile (balanced, performance, power-saver)
func GetCurrentProfile() string {
	// Use direct D-Bus call instead of powerprofilesctl (54x faster: 3.4ms vs 185ms)
	cmd := exec.Command("busctl", "--system", "get-property",
		"net.hadess.PowerProfiles",
		"/net/hadess/PowerProfiles",
		"net.hadess.PowerProfiles",
		"ActiveProfile")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	// Parse D-Bus output: s "balanced" -> balanced
	result := strings.TrimSpace(string(output))
	if strings.HasPrefix(result, "s \"") && strings.HasSuffix(result, "\"") {
		result = result[3 : len(result)-1]
	}

	return result
}

// IsHibernationAvailable checks if hibernation is supported and configured
func IsHibernationAvailable() bool {
	// Check if hibernation kernel interface exists
	if _, err := os.Stat("/sys/power/image_size"); err != nil {
		return false
	}

	// Sum all swap sizes (excluding zram)
	swapSizeKB := getSwapSize()
	swapSize := 1024 * swapSizeKB

	// Get hibernation image size
	imageSize := getHibernationImageSize()

	// Check if swap is large enough and mkinitcpio config exists
	_, err := os.Stat("/etc/mkinitcpio.conf.d/hoopoo_resume.conf")
	return swapSize > imageSize && err == nil
}

// getSwapSize returns total swap size in KB (excluding zram)
func getSwapSize() int {
	file, err := os.Open("/proc/swaps")
	if err != nil {
		return 0
	}
	defer file.Close()

	var total int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		// Skip header and zram devices
		if strings.HasPrefix(line, "Filename") || strings.Contains(line, "zram") {
			continue
		}

		// Parse size from third column
		fields := strings.Fields(line)
		if len(fields) >= 3 {
			if size, err := strconv.Atoi(fields[2]); err == nil {
				total += size
			}
		}
	}

	return total
}

// getHibernationImageSize returns the hibernation image size in bytes
func getHibernationImageSize() int {
	data, err := os.ReadFile("/sys/power/image_size")
	if err != nil {
		return 0
	}

	size, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0
	}

	return size
}
