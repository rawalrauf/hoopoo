// hoopoo:summary=Print debugging information.
// hoopoo:args=[--no-sudo] [--print]
// hoopoo:examples=hoopoo debug --print --no-sudo
// hoopoo:requires-sudo=true

package cmd_debug

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"os/exec"
	"time"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	noSudo := false
	printOnly := false

	for _, arg := range argv {
		switch arg {
		case "--no-sudo":
			noSudo = true
		case "--print":
			printOnly = true
		default:
			fmt.Fprintf(os.Stderr, "Unknown option: %s\n", arg)
			fmt.Fprintln(os.Stderr, "Usage: hoopoo debug [--no-sudo] [--print]")
			os.Exit(1)
		}
	}

	logFile := "/tmp/hoopoo-debug.log"
	content := generateDebugLog(noSudo)

	if err := os.WriteFile(logFile, []byte(content), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write log: %v\n", err)
		os.Exit(1)
	}

	if printOnly {
		fmt.Print(content)
		return
	}

	options := []string{"View log", "Save in current directory"}
	if isOnline() {
		options = append([]string{"Upload log"}, options...)
	}

	cmd := exec.Command("gum", "choose")
	cmd.Args = append(cmd.Args, options...)
	cmd.Stderr = os.Stderr
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		os.Exit(0)
	}

	action := out.String()[:len(out.String())-1]

	switch action {
	case "Upload log":
		uploadLog(logFile)
	case "View log":
		cmd := exec.Command("less", "-f", logFile)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Run()
	case "Save in current directory":
		saveLog(logFile)
	}
}

func generateDebugLog(noSudo bool) string {
	var buf bytes.Buffer

	buf.WriteString(fmt.Sprintf("Date: %s\n", time.Now().Format(time.RFC1123)))
	
	hostname, _ := os.Hostname()
	buf.WriteString(fmt.Sprintf("Hostname: %s\n", hostname))

	branch := getBranch()
	buf.WriteString(fmt.Sprintf("Hoopoo Branch: %s\n\n", branch))

	buf.WriteString("=========================================\n")
	buf.WriteString("SYSTEM INFORMATION\n")
	buf.WriteString("=========================================\n")
	buf.WriteString(runCmd("inxi", "-Farz", "--color", "0"))
	buf.WriteString("\n")

	buf.WriteString("=========================================\n")
	buf.WriteString("DMESG\n")
	buf.WriteString("=========================================\n")
	if noSudo {
		buf.WriteString("(skipped - --no-sudo flag used)\n")
	} else {
		buf.WriteString(runCmd("sudo", "dmesg"))
	}
	buf.WriteString("\n")

	buf.WriteString("=========================================\n")
	buf.WriteString("JOURNALCTL (CURRENT BOOT, WARNINGS+ERRORS)\n")
	buf.WriteString("=========================================\n")
	buf.WriteString(runCmd("journalctl", "-b", "-p", "4..1"))
	buf.WriteString("\n")

	buf.WriteString("=========================================\n")
	buf.WriteString("INSTALLED PACKAGES\n")
	buf.WriteString("=========================================\n")
	buf.WriteString(getInstalledPackages())

	return buf.String()
}

func getBranch() string {
	out, err := exec.Command("git", "-C", paths.Hoopoo(), "branch", "--show-current").Output()
	if err != nil {
		return "unknown"
	}
	return string(bytes.TrimSpace(out))
}

func runCmd(name string, args ...string) string {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Sprintf("(error running %s: %v)\n", name, err)
	}
	return string(out)
}

func getInstalledPackages() string {
	cmd := exec.Command("bash", "-c", `{ expac -S '%n %v (%r)' $(pacman -Qqe) 2>/dev/null; comm -13 <(pacman -Sql | sort) <(pacman -Qqe | sort) | xargs -r expac -Q '%n %v (AUR)'; } | sort`)
	out, _ := cmd.Output()
	return string(out)
}

func isOnline() bool {
	conn, err := net.DialTimeout("tcp", "8.8.8.8:53", 2*time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func uploadLog(logFile string) {
	fmt.Println("Uploading debug log to logs.hoopoo.net...")
	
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

	url := string(bytes.TrimSpace(out))
	fmt.Println("✓ Log uploaded successfully!")
	fmt.Println("Share this URL:")
	fmt.Println()
	fmt.Printf("  %s\n", url)
}

func saveLog(logFile string) {
	cwd, _ := os.Getwd()
	dest := cwd + "/hoopoo-debug.log"
	
	content, err := os.ReadFile(logFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read log: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(dest, content, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save log: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Log saved to %s\n", dest)
}
