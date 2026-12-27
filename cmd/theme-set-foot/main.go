// hoopoo:summary=Apply current Hoopoo theme colors to running Foot terminals.
// hoopoo:args=
// hoopoo:examples=hoopoo theme set foot
// hoopoo:hidden=true

package cmd_theme_set_foot

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"hoopoo/pkg/system/paths"
	"hoopoo/pkg/system/process"
)

func Run(argv []string) {
	footTheme := filepath.Join(paths.UserConfig(), "hoopoo/current/theme/foot.ini")
	
	if _, err := os.Stat(footTheme); os.IsNotExist(err) {
		return
	}

	if !process.IsRunning("foot") {
		return
	}

	osc := buildOSCSequences(footTheme)
	if osc == "" {
		return
	}

	pids := process.GetPIDs("foot")
	for _, pid := range pids {
		childPIDs := process.GetChildPIDs(pid)
		for _, childPID := range childPIDs {
			ttyPath := fmt.Sprintf("/proc/%d/fd/1", childPID)
			ttyLink, err := os.Readlink(ttyPath)
			if err != nil {
				continue
			}
			
			if strings.HasPrefix(ttyLink, "/dev/pts/") {
				if tty, err := os.OpenFile(ttyLink, os.O_WRONLY, 0); err == nil {
					tty.WriteString(osc)
					tty.Close()
				}
			}
		}
	}
}

func buildOSCSequences(footTheme string) string {
	file, err := os.Open(footTheme)
	if err != nil {
		return ""
	}
	defer file.Close()

	var osc strings.Builder
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.Contains(line, "=") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "foreground":
			osc.WriteString(fmt.Sprintf("\033]10;#%s\007", value))
		case "background":
			osc.WriteString(fmt.Sprintf("\033]11;#%s\007", value))
		case "cursor":
			colorParts := strings.Fields(value)
			if len(colorParts) >= 2 {
				osc.WriteString(fmt.Sprintf("\033]12;#%s\007", colorParts[1]))
			}
		case "selection-background":
			osc.WriteString(fmt.Sprintf("\033]17;#%s\007", value))
		case "selection-foreground":
			osc.WriteString(fmt.Sprintf("\033]19;#%s\007", value))
		default:
			if strings.HasPrefix(key, "regular") {
				idx := strings.TrimPrefix(key, "regular")
				osc.WriteString(fmt.Sprintf("\033]4;%s;#%s\007", idx, value))
			} else if strings.HasPrefix(key, "bright") {
				idx := strings.TrimPrefix(key, "bright")
				var num int
				fmt.Sscanf(idx, "%d", &num)
				osc.WriteString(fmt.Sprintf("\033]4;%d;#%s\007", num+8, value))
			}
		}
	}

	return osc.String()
}
