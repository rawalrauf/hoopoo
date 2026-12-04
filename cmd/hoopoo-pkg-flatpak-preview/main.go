// Helper command to show flatpak preview info (called by fzf)
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		os.Exit(0)
	}

	line := os.Args[1]
	parts := strings.Split(line, "\t")
	if len(parts) < 2 {
		os.Exit(0)
	}

	appID := parts[1]

	// Get verified status (with timeout)
	verified := getVerified(appID)

	// Get developer and homepage from appstream
	developer, homepage := getAppStreamInfo(appID)

	// Get flatpak info and format
	formatFlatpakInfo(appID, developer, homepage, verified)
}

func getVerified(appID string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "curl", "-s", "https://flathub.org/api/v2/appstream/"+appID)
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	var data map[string]interface{}
	if err := json.Unmarshal(output, &data); err != nil {
		return ""
	}

	if metadata, ok := data["metadata"].(map[string]interface{}); ok {
		if v, ok := metadata["flathub::verification::verified"].(bool); ok {
			if v {
				return "Yes"
			}
			return "No"
		}
	}
	return ""
}

func getAppStreamInfo(appID string) (string, string) {
	cmd := exec.Command("appstreamcli", "dump", appID)
	output, _ := cmd.Output()

	lines := strings.Split(string(output), "\n")
	var developer, homepage string
	inDeveloper := false

	for _, line := range lines {
		if strings.Contains(line, "<developer") {
			inDeveloper = true
		}
		if inDeveloper && strings.Contains(line, "<name>") {
			developer = extractTag(line, "name")
			inDeveloper = false
		}
		if strings.Contains(line, `<url type="homepage">`) {
			homepage = extractTag(line, "url")
		}
	}

	if homepage == "" {
		homepage = "Not provided"
	}

	return developer, homepage
}

func extractTag(line, tag string) string {
	start := strings.Index(line, "<"+tag)
	if start == -1 {
		return ""
	}
	start = strings.Index(line[start:], ">") + start + 1
	end := strings.Index(line[start:], "</") + start
	if end <= start {
		return ""
	}
	return strings.TrimSpace(line[start:end])
}

func formatFlatpakInfo(appID, developer, homepage, verified string) {
	cmd := exec.Command("flatpak", "remote-info", "flathub", appID)
	output, err := cmd.Output()
	if err != nil {
		return
	}

	fields := make(map[string]string)
	var summary string
	lineNum := 0

	for _, line := range bytes.Split(output, []byte("\n")) {
		lineNum++
		lineStr := string(line)

		// Skip first line (blank)
		if lineNum == 1 {
			continue
		}

		// Line 2 is summary
		if lineNum == 2 && !strings.Contains(lineStr, ":") {
			summary = strings.TrimSpace(lineStr)
			continue
		}

		// Skip unwanted fields
		trimmed := strings.TrimSpace(lineStr)
		if strings.HasPrefix(trimmed, "Commit:") || strings.HasPrefix(trimmed, "Parent:") ||
			strings.HasPrefix(trimmed, "Subject:") || strings.HasPrefix(trimmed, "Date:") ||
			strings.HasPrefix(trimmed, "Timestamp:") || strings.HasPrefix(trimmed, "Ref:") {
			continue
		}

		// Parse field:value
		if strings.Contains(trimmed, ":") {
			parts := strings.SplitN(trimmed, ":", 2)
			if len(parts) == 2 {
				field := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])
				fields[field] = value
			}
		}
	}

	// Print formatted output
	if id := fields["ID"]; id != "" {
		fmt.Printf("%-16s: %s\n", "ID", id)
	}
	if version := fields["Version"]; version != "" {
		fmt.Printf("%-16s: %s\n", "Version", version)
	} else {
		fmt.Printf("%-16s: %s\n", "Version", "Not available")
	}
	if summary != "" {
		fmt.Printf("%-16s: %s\n", "Summary", summary)
	} else {
		fmt.Printf("%-16s: %s\n", "Summary", "No description")
	}
	if arch := fields["Arch"]; arch != "" {
		fmt.Printf("%-16s: %s\n", "Architecture", arch)
	}
	fmt.Printf("%-16s: %s\n", "Homepage", homepage)
	if license := fields["License"]; license != "" {
		fmt.Printf("%-16s: %s\n", "License", license)
	} else {
		fmt.Printf("%-16s: %s\n", "License", "Not specified")
	}
	if developer != "" {
		fmt.Printf("%-16s: %s\n", "Developer", developer)
	}
	if verified != "" {
		fmt.Printf("%-16s: %s\n", "Verified", verified)
	}
	if size := fields["Download Size"]; size != "" {
		fmt.Printf("%-16s: %s\n", "Download Size", size)
	}
	if size := fields["Installed Size"]; size != "" {
		fmt.Printf("%-16s: %s\n", "Installed Size", size)
	}
	if branch := fields["Branch"]; branch != "" {
		fmt.Printf("%-16s: %s\n", "Branch", branch)
	}
	if runtime := fields["Runtime"]; runtime != "" {
		fmt.Printf("%-16s: %s\n", "Runtime", runtime)
	}
	if sdk := fields["Sdk"]; sdk != "" {
		fmt.Printf("%-16s: %s\n", "Sdk", sdk)
	}
	if coll := fields["Collection"]; coll != "" {
		fmt.Printf("%-16s: %s\n", "Collection", coll)
	}
}
