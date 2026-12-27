// hoopoo:summary=Switch between audio outputs while preserving the mute status. By default mapped to Super + Mute.

package cmd_audio_output_switch

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type Sink struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Mute        bool                   `json:"mute"`
	Volume      map[string]interface{} `json:"volume"`
	Ports       []interface{}          `json:"ports"`
	Properties  map[string]string      `json:"properties"`
}

func Run(argv []string) {
	sinks := getAvailableSinks()
	if len(sinks) == 0 {
		exec.Command("hoopoo", "swayosd", "client", "--custom-message", "No audio devices found").Run()
		os.Exit(1)
	}

	currentSink := getCurrentSink()
	nextSink := getNextSink(sinks, currentSink)

	description := getSinkDescription(nextSink)
	volume := getSinkVolume(nextSink)
	muted := nextSink.Mute
	icon := getVolumeIcon(volume, muted)

	if nextSink.Name != currentSink {
		setSink(nextSink)
	}

	exec.Command("hoopoo", "swayosd", "client", "--custom-message", description, "--custom-icon", icon).Run()
}

func getAvailableSinks() []Sink {
	out, err := exec.Command("pactl", "-f", "json", "list", "sinks").Output()
	if err != nil {
		return nil
	}

	var allSinks []Sink
	json.Unmarshal(out, &allSinks)

	var available []Sink
	for _, sink := range allSinks {
		if len(sink.Ports) == 0 || hasAvailablePort(sink.Ports) {
			available = append(available, sink)
		}
	}
	return available
}

func hasAvailablePort(ports []interface{}) bool {
	for _, port := range ports {
		if p, ok := port.(map[string]interface{}); ok {
			if avail, ok := p["availability"].(string); ok && avail != "not available" {
				return true
			}
		}
	}
	return false
}

func getCurrentSink() string {
	out, _ := exec.Command("pactl", "get-default-sink").Output()
	return strings.TrimSpace(string(out))
}

func getNextSink(sinks []Sink, current string) Sink {
	currentIndex := -1
	for i, sink := range sinks {
		if sink.Name == current {
			currentIndex = i
			break
		}
	}

	nextIndex := 0
	if currentIndex >= 0 {
		nextIndex = (currentIndex + 1) % len(sinks)
	}
	return sinks[nextIndex]
}

func getSinkDescription(sink Sink) string {
	if sink.Description != "" && sink.Description != "(null)" && sink.Description != "null" {
		return sink.Description
	}

	if deviceID := sink.Properties["device.id"]; deviceID != "" {
		if desc := wpctlGetName(deviceID); desc != "" {
			return desc
		}
	}

	if objectID := sink.Properties["object.id"]; objectID != "" {
		if desc := wpctlGetName(objectID); desc != "" {
			return desc
		}
	}

	return "Audio Device"
}

func wpctlGetName(id string) string {
	out, err := exec.Command("wpctl", "status").Output()
	if err != nil {
		return ""
	}

	re := regexp.MustCompile(`\*?\s+` + id + `\.\s+(.+?)(?:\s+\[|$)`)
	if match := re.FindStringSubmatch(string(out)); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}
	return ""
}

func getSinkVolume(sink Sink) int {
	for _, v := range sink.Volume {
		if vm, ok := v.(map[string]interface{}); ok {
			if vp, ok := vm["value_percent"].(string); ok {
				vol, _ := strconv.Atoi(strings.TrimSuffix(vp, "%"))
				return vol
			}
		}
	}
	return 0
}

func getVolumeIcon(volume int, muted bool) string {
	state := "high"
	if muted || volume == 0 {
		state = "muted"
	} else if volume <= 33 {
		state = "low"
	} else if volume <= 66 {
		state = "medium"
	}
	return fmt.Sprintf("sink-volume-%s-symbolic", state)
}

func setSink(sink Sink) {
	objectID := sink.Properties["object.id"]
	if objectID != "" {
		exec.Command("wpctl", "set-default", objectID).Run()
	}
}
