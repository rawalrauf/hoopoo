// hoopoo:summary=Adjust keyboard backlight brightness using available steps.
// hoopoo:args=<up|down|cycle|off|restore>

package cmd_brightness_keyboard

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"hoopoo/pkg/backlight/keyboard"
)

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		argv = append(argv, "up")
	}

	direction := argv[0]

	device, err := keyboard.GetDeviceName()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	stateFile := keyboard.StateFile()
	trackerFile := keyboard.TrackerFile()

	if direction == "off" {
		lock, err := keyboard.LockFile(stateFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer lock.Close()

		if trackerValue, err := keyboard.ReadStateFile(trackerFile); err == nil {
			if err := keyboard.WriteStateFile(stateFile, trackerValue); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}

		if err := setBrightness(device, 0); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if direction == "restore" {
		lock, err := keyboard.LockFile(stateFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer lock.Close()

		var saved int
		var found bool

		if val, err := keyboard.ReadStateFile(stateFile); err == nil {
			saved = val
			found = true
		} else if val, err := keyboard.ReadStateFile(trackerFile); err == nil {
			saved = val
			found = true
		}

		if found {
			if err := setBrightness(device, saved); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
		return
	}

	type result struct {
		value int
		err   error
	}

	currentCh := make(chan result, 1)
	maxCh := make(chan result, 1)

	go func() {
		val, err := keyboard.GetBrightness()
		currentCh <- result{val, err}
	}()

	go func() {
		val, err := keyboard.GetMaxBrightness()
		maxCh <- result{val, err}
	}()

	currentResult := <-currentCh
	maxResult := <-maxCh

	if currentResult.err != nil {
		fmt.Fprintln(os.Stderr, currentResult.err)
		os.Exit(1)
	}

	if maxResult.err != nil {
		fmt.Fprintln(os.Stderr, maxResult.err)
		os.Exit(1)
	}

	current := currentResult.value
	max := maxResult.value

	step := keyboard.CalculateStep(max)
	newBrightness := keyboard.CalculateNewBrightness(current, max, step, direction)

	if err := setBrightness(device, newBrightness); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if keyboard.IsInotifyEnabled() {
		keyboard.WriteStateFile(trackerFile, newBrightness)
	}

	percent := (newBrightness * 100) / max
	cmd := exec.Command("hoopoo", "swayosd", "kbd", "brightness", fmt.Sprintf("%d", percent))
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
	cmd.Start()
}

func setBrightness(device string, level int) error {
	cmd := exec.Command("brightnessctl", "-d", device, "set", fmt.Sprintf("%d", level))
	cmd.Stdout = nil
	cmd.Stderr = nil
	return cmd.Run()
}
