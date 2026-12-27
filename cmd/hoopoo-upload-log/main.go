// hoopoo:summary=Upload logs to logs.hoopoo.net.
// hoopoo:args=[install|this-boot|last-boot|installed|system-info]
// hoopoo:hidden=true

package cmd_upload_log

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func Run(argv []string) {
	logType := "install"
	if (len(argv)+1) > 1 {
		logType = argv[0]
	}

	tempLog := "/tmp/upload-log.txt"
	systemInfo := getSystemInfo()

	var content string
	var description string

	switch logType {
	case "install":
		content, description = getInstallLogs(systemInfo)
	case "this-boot":
		content, description = getBootLogs(systemInfo, "0")
	case "last-boot":
		content, description = getBootLogs(systemInfo, "-1")
	case "installed", "system-info":
		content, description = getSystemInfoLogs(systemInfo)
	default:
		fmt.Fprintln(os.Stderr, "Usage: hoopoo upload log [install|this-boot|last-boot|installed|system-info]")
		fmt.Fprintln(os.Stderr, "  install      - Upload installation logs (default)")
		fmt.Fprintln(os.Stderr, "  this-boot    - Upload logs from current boot")
		fmt.Fprintln(os.Stderr, "  last-boot    - Upload logs from previous boot")
		fmt.Fprintln(os.Stderr, "  installed    - Upload system info and installed packages")
		os.Exit(1)
	}

	if content == "" {
		fmt.Fprintln(os.Stderr, "Error: No logs found")
		os.Exit(1)
	}

	if err := os.WriteFile(tempLog, []byte(content), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing log file: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(description)
	fmt.Println()
	uploadLog(tempLog)
}

func getSystemInfo() string {
	var buf bytes.Buffer
	buf.WriteString("=========================================\n")
	buf.WriteString("SYSTEM INFORMATION\n")
	buf.WriteString("=========================================\n")

	if _, err := exec.LookPath("fastfetch"); err == nil {
		out, _ := exec.Command("fastfetch", "--logo", "none", "--pipe").Output()
		buf.Write(out)
	} else {
		hostname, _ := os.Hostname()
		buf.WriteString(fmt.Sprintf("Hostname: %s\n", hostname))
		out, _ := exec.Command("uname", "-r").Output()
		buf.WriteString(fmt.Sprintf("Kernel: %s", string(out)))
		dateOut, _ := exec.Command("date").Output()
		buf.WriteString(fmt.Sprintf("Date: %s", string(dateOut)))
	}

	buf.WriteString("\n=========================================\n")
	buf.WriteString("LOG CONTENT\n")
	buf.WriteString("=========================================\n\n")
	return buf.String()
}

func getInstallLogs(systemInfo string) (string, string) {
	var buf bytes.Buffer
	buf.WriteString(systemInfo)

	archinstallLog := "/var/log/archinstall/install.log"
	hoopooLog := "/var/log/hoopoo-install.log"

	// Check /mnt first (live ISO context)
	if _, err := os.Stat("/mnt/var/log/hoopoo-install.log"); err == nil {
		hoopooLog = "/mnt/var/log/hoopoo-install.log"
	}

	// Add archinstall log
	if content, err := os.ReadFile(archinstallLog); err == nil && len(content) > 0 {
		buf.Write(content)
	}

	// Add hoopoo install log
	if content, err := os.ReadFile(hoopooLog); err == nil && len(content) > 0 {
		buf.WriteString(fmt.Sprintf("\n========================================\nHOOPOO INSTALL LOG (%s)\n========================================\n\n", hoopooLog))
		buf.Write(content)
	} else {
		fmt.Fprintln(os.Stderr, "Warning: hoopoo install log not found (looked at /mnt/var/log/ and /var/log/)")
	}

	if buf.Len() == len(systemInfo) {
		return "", ""
	}

	return buf.String(), "Uploading installation log to logs.hoopoo.net..."
}

func getBootLogs(systemInfo string, boot string) (string, string) {
	var buf bytes.Buffer
	buf.WriteString(systemInfo)

	out, err := exec.Command("journalctl", "-b", boot).Output()
	if err != nil || len(out) == 0 {
		return "", ""
	}
	buf.Write(out)

	desc := "Uploading current boot logs to logs.hoopoo.net..."
	if boot == "-1" {
		desc = "Uploading previous boot logs to logs.hoopoo.net..."
	}

	return buf.String(), desc
}

func getSystemInfoLogs(systemInfo string) (string, string) {
	var buf bytes.Buffer
	buf.WriteString(systemInfo)

	buf.WriteString("\n=========================================\n")
	buf.WriteString("INSTALLED PACKAGES (pacman -Q)\n")
	buf.WriteString("=========================================\n")
	
	out, err := exec.Command("pacman", "-Q").Output()
	if err != nil {
		buf.WriteString("Failed to get package list\n")
	} else {
		buf.Write(out)
	}

	return buf.String(), "Uploading system information to logs.hoopoo.net..."
}

func uploadLog(logFile string) {
	cmd := exec.Command("curl", "-sf", "-F", "file=@"+logFile, "https://logs.hoopoo.net/")
	out, err := cmd.CombinedOutput()

	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: Failed to upload log file")
		if len(out) > 0 {
			fmt.Fprintf(os.Stderr, "curl error: %s\n", string(out))
		}
		os.Exit(1)
	}

	if len(out) == 0 {
		fmt.Fprintln(os.Stderr, "Error: Upload returned no URL")
		os.Exit(1)
	}

	url := strings.TrimSpace(string(out))
	fmt.Println("✓ Log uploaded successfully!")
	fmt.Println("Share this URL:")
	fmt.Println()
	fmt.Printf("  %s\n", url)
}
