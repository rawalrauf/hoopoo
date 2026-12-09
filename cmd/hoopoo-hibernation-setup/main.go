// hoopoo:summary=Set up hibernation with swap and boot resume configuration
// hoopoo:requires-sudo=true
// hoopoo:args=[--force] [--no-rebuild]

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"hoopoo/pkg/system/paths"
)

func main() {
	force := false
	noRebuild := false

	for _, arg := range os.Args[1:] {
		switch arg {
		case "--force":
			force = true
		case "--no-rebuild":
			noRebuild = true
		}
	}

	// Check if hibernation is supported
	if !fileExists("/sys/power/image_size") {
		fmt.Fprintln(os.Stderr, "Hibernation is not supported on your system")
		os.Exit(0)
	}

	// When --no-rebuild is set, the caller is responsible for the UKI rebuild
	if !noRebuild {
		if _, err := exec.LookPath("limine-mkinitcpio"); err != nil {
			fmt.Println("Skipping hibernation setup (requires Limine bootloader)")
			os.Exit(0)
		}
	}

	mkinitcpioConf := "/etc/mkinitcpio.conf.d/hoopoo_resume.conf"
	swapFile := "/swap/swapfile"
	resumeDropIn := "/etc/limine-entry-tool.d/resume.conf"

	// Check if hibernation is already configured
	if fileExists(mkinitcpioConf) && fileContains(mkinitcpioConf, "HOOKS+=(resume)") {
		// Fix empty resume_offset if btrfs map-swapfile failed during initial setup
		if fileExists(resumeDropIn) && fileContains(resumeDropIn, `resume_offset="$`) && fileExists(swapFile) {
			cmd := exec.Command("sudo", "btrfs", "inspect-internal", "map-swapfile", "-r", swapFile)
			if output, err := cmd.Output(); err == nil {
				resumeOffset := strings.TrimSpace(string(output))
				if resumeOffset != "" {
					fmt.Printf("Fixing empty resume_offset (%s)\n", resumeOffset)
					exec.Command("sudo", "sed", "-i", `s/resume_offset="$/resume_offset=`+resumeOffset+`"/`, resumeDropIn).Run()
					exec.Command("sudo", "sed", "-i", `s/resume_offset="$/resume_offset=`+resumeOffset+`"/`, "/etc/default/limine").Run()
					if !noRebuild {
						exec.Command("sudo", "limine-mkinitcpio").Run()
					}
				}
			}
		}
		fmt.Println("Hibernation is already set up")
		os.Exit(0)
	}

	if !force {
		memTotalHuman := getMemTotalHuman()
		if !gumConfirm(fmt.Sprintf("Use %s on boot drive to make hibernation available?", memTotalHuman)) {
			os.Exit(0)
		}
	}

	swapSubvolume := "/swap"

	// Create btrfs subvolume for swap
	if !btrfsSubvolumeExists(swapSubvolume) {
		fmt.Println("Creating Btrfs subvolume")
		cmd := exec.Command("sudo", "btrfs", "subvolume", "create", swapSubvolume)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Run()
		cmd = exec.Command("sudo", "chattr", "+C", swapSubvolume)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Run()
	}

	// Create swapfile
	if !swaplabelExists(swapFile) {
		fmt.Println("Creating swapfile in Btrfs subvolume")
		memTotalKB := getMemTotalKB()
		cmd := exec.Command("sudo", "btrfs", "filesystem", "mkswapfile", "-s", memTotalKB, swapFile)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Run()
	}

	// Add swapfile to fstab
	if !fileContains("/etc/fstab", swapFile) {
		fmt.Println("Adding swapfile to /etc/fstab")
		timestamp := time.Now().Format("20060102150405")
		exec.Command("sudo", "cp", "-a", "/etc/fstab", "/etc/fstab."+timestamp+".back").Run()
		fstabEntry := fmt.Sprintf("\n# Btrfs swapfile for system hibernation\n%s none swap defaults,pri=0 0 0\n", swapFile)
		cmd := exec.Command("sudo", "tee", "-a", "/etc/fstab")
		cmd.Stdin = strings.NewReader(fstabEntry)
		cmd.Run()
	}

	// Enable swap
	if !swapShowContains(swapFile) {
		fmt.Printf("Enabling swap on %s\n", swapFile)
		cmd := exec.Command("sudo", "swapon", "-p", "0", swapFile)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Run()
	}

	// Add resume hook to mkinitcpio
	exec.Command("sudo", "mkdir", "-p", "/etc/mkinitcpio.conf.d").Run()
	fmt.Printf("Adding resume hook to %s\n", mkinitcpioConf)
	cmd := exec.Command("sudo", "tee", mkinitcpioConf)
	cmd.Stdin = strings.NewReader("HOOKS+=(resume)\n")
	cmd.Run()

	// Ensure keyboard backlight doesn't prevent sleep
	hoopooPath := paths.Hoopoo()
	exec.Command("sudo", "cp", "-p",
		hoopooPath+"/default/systemd/system-sleep/keyboard-backlight",
		"/usr/lib/systemd/system-sleep/").Run()

	// Add resume= kernel parameters
	if !fileExists(resumeDropIn) {
		fmt.Println("Adding resume kernel parameters")
		exec.Command("sudo", "swapon", "-p", "0", swapFile).Run()

		// Get resume device
		cmd := exec.Command("findmnt", "-no", "SOURCE", "-T", swapFile)
		output, _ := cmd.Output()
		resumeDevice := strings.TrimSpace(string(output))
		// Remove [subvol] part - bash: sed 's/\[.*\]//'
		if idx := strings.Index(resumeDevice, "["); idx != -1 {
			resumeDevice = resumeDevice[:idx]
		}

		// Get resume offset
		cmd = exec.Command("sudo", "btrfs", "inspect-internal", "map-swapfile", "-r", swapFile)
		output, err := cmd.Output()
		if err == nil {
			resumeOffset := strings.TrimSpace(string(output))
			if resumeOffset != "" {
				exec.Command("sudo", "mkdir", "-p", "/etc/limine-entry-tool.d").Run()
				content := fmt.Sprintf(`KERNEL_CMDLINE[default]+=" resume=%s resume_offset=%s"`, resumeDevice, resumeOffset)

				cmd = exec.Command("sudo", "tee", resumeDropIn)
				cmd.Stdin = strings.NewReader(content + "\n")
				cmd.Run()

				cmd = exec.Command("sudo", "tee", "-a", "/etc/default/limine")
				cmd.Stdin = strings.NewReader(content + "\n")
				cmd.Run()
			}
		} else {
			fmt.Fprintf(os.Stderr, "Warning: Could not determine resume offset for %s\n", swapFile)
		}
	}

	// Use ACPI alarm for RTC wakeup on s2idle systems
	if fileContains("/sys/power/mem_sleep", "[s2idle]") {
		limineDropIn := "/etc/limine-entry-tool.d/rtc-alarm.conf"
		if !fileExists(limineDropIn) {
			fmt.Println("Enabling ACPI RTC alarm for s2idle suspend")
			exec.Command("sudo", "mkdir", "-p", "/etc/limine-entry-tool.d").Run()
			content := `KERNEL_CMDLINE[default]+=" rtc_cmos.use_acpi_alarm=1"`

			cmd := exec.Command("sudo", "tee", limineDropIn)
			cmd.Stdin = strings.NewReader(content + "\n")
			cmd.Run()

			cmd = exec.Command("sudo", "tee", "-a", "/etc/default/limine")
			cmd.Stdin = strings.NewReader(content + "\n")
			cmd.Run()
		}
	}

	if !noRebuild {
		fmt.Println("Regenerating initramfs...")
		cmd := exec.Command("sudo", "limine-mkinitcpio")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Run()
		fmt.Println()
	}

	if !force && !noRebuild && gumConfirm("Reboot to enable hibernation?") {
		exec.Command("hoopoo", "system", "reboot").Run()
	}
}

// Helper functions

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func fileContains(path, substr string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return strings.Contains(string(data), substr)
}

func btrfsSubvolumeExists(path string) bool {
	cmd := exec.Command("sudo", "btrfs", "subvolume", "show", path)
	return cmd.Run() == nil
}

func swaplabelExists(path string) bool {
	cmd := exec.Command("sudo", "swaplabel", path)
	return cmd.Run() == nil
}

func swapShowContains(text string) bool {
	cmd := exec.Command("swapon", "--show")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), text)
}

func getMemTotalHuman() string {
	cmd := exec.Command("free", "--human")
	output, err := cmd.Output()
	if err != nil {
		return "unknown"
	}
	// Parse: Mem:          15Gi       4.9Gi       7.8Gi
	// Extract second field from line starting with "Mem:"
	for _, line := range strings.Split(string(output), "\n") {
		if strings.HasPrefix(line, "Mem:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				return fields[1]
			}
		}
	}
	return "unknown"
}

func getMemTotalKB() string {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return "4G"
	}
	// Parse: MemTotal:       16331516 kB
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "MemTotal:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				return fields[1] + "k"
			}
		}
	}
	return "4G"
}

func gumConfirm(message string) bool {
	cmd := exec.Command("gum", "confirm", message)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run() == nil
}
