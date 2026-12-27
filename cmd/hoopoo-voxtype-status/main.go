// hoopoo:summary=Clean up the voxtype --follow child when Waybar reloads.

package cmd_voxtype_status

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
)

func Run(argv []string) {
	// Setup signal handling to kill child process on exit
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Check if voxtype command exists
	if _, err := exec.LookPath("voxtype"); err != nil {
		fmt.Println(`{"alt": "", "tooltip": ""}`)
		return
	}

	// Start voxtype status --follow
	cmd := exec.Command("voxtype", "status", "--follow", "--extended", "--format", "json")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Println(`{"alt": "", "tooltip": ""}`)
		return
	}

	if err := cmd.Start(); err != nil {
		fmt.Println(`{"alt": "", "tooltip": ""}`)
		return
	}

	// Kill child process on signal
	go func() {
		<-sigChan
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
		os.Exit(0)
	}()

	// Stream and transform JSON output
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()

		var data map[string]interface{}
		if err := json.Unmarshal([]byte(line), &data); err != nil {
			continue
		}

		// Add alt field from class
		if class, ok := data["class"].(string); ok {
			data["alt"] = class
		}

		output, err := json.Marshal(data)
		if err != nil {
			continue
		}

		fmt.Println(string(output))
	}

	cmd.Wait()
}
