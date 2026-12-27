// hoopoo:summary=Set the Plymouth boot theme colors and logo
// hoopoo:args=<background-hex> <text-hex> <path-to-logo.png> [surface-hex]
// hoopoo:examples=hoopoo plymouth set '#1d2021' '#ebdbb2' ~/.config/hoopoo/current/theme/plymouth/logo.png
// hoopoo:requires-sudo=true

package cmd_plymouth_set

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	if (len(argv)+1) < 4 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo plymouth set <background-hex> <text-hex> <path-to-logo.png> [surface-hex]")
		os.Exit(1)
	}

	bgHex := strings.TrimPrefix(argv[0], "#")
	textHex := strings.TrimPrefix(argv[1], "#")
	logoPath := argv[2]
	surfaceHex := bgHex
	if (len(argv)+1) > 4 {
		surfaceHex = strings.TrimPrefix(argv[3], "#")
	}

	if err := validateHex(bgHex); err != nil {
		fmt.Fprintf(os.Stderr, "Invalid background color: %s (expected #RRGGBB)\n", argv[0])
		os.Exit(1)
	}

	if err := validateHex(textHex); err != nil {
		fmt.Fprintf(os.Stderr, "Invalid text color: %s (expected #RRGGBB)\n", argv[1])
		os.Exit(1)
	}

	if _, err := os.Stat(logoPath); err != nil {
		fmt.Fprintf(os.Stderr, "Logo file not found: %s\n", logoPath)
		os.Exit(1)
	}

	r, g, b := hexToRGB(bgHex)

	themeDir := "/usr/share/plymouth/themes/hoopoo"
	stagingDir, _ := os.MkdirTemp("", "plymouth-")
	defer os.RemoveAll(stagingDir)

	sourceDir := filepath.Join(paths.Hoopoo(), "default", "plymouth")
	files, _ := filepath.Glob(filepath.Join(sourceDir, "*"))
	for _, file := range files {
		info, _ := os.Stat(file)
		if !info.IsDir() {
			dest := filepath.Join(stagingDir, filepath.Base(file))
			exec.Command("cp", file, dest).Run()
		}
	}
	exec.Command("cp", logoPath, filepath.Join(stagingDir, "logo.png")).Run()

	scriptFile := filepath.Join(stagingDir, "hoopoo.script")
	content, _ := os.ReadFile(scriptFile)
	newContent := regexp.MustCompile(`Window\.SetBackgroundTopColor\(.*\);`).
		ReplaceAllString(string(content), fmt.Sprintf("Window.SetBackgroundTopColor(%.3f, %.3f, %.3f);", r, g, b))
	newContent = regexp.MustCompile(`Window\.SetBackgroundBottomColor\(.*\);`).
		ReplaceAllString(newContent, fmt.Sprintf("Window.SetBackgroundBottomColor(%.3f, %.3f, %.3f);", r, g, b))
	os.WriteFile(scriptFile, []byte(newContent), 0644)

	for _, asset := range []string{"bullet.png", "entry.png", "lock.png", "progress_bar.png"} {
		recolorPNG(filepath.Join(stagingDir, asset), filepath.Join(stagingDir, asset), "#"+textHex)
	}
	recolorPNG(filepath.Join(stagingDir, "progress_box.png"), filepath.Join(stagingDir, "progress_box.png"), "#"+surfaceHex)

	exec.Command("sudo", "cp", "-a", stagingDir+"/.", themeDir+"/").Run()
	exec.Command("sudo", "plymouth-set-default-theme", "hoopoo").Run()

	checkCmd := exec.Command("hoopoo", "cmd", "present", "limine-mkinitcpio")
	if checkCmd.Run() == nil {
		initramfsCmd := exec.Command("sudo", "limine-mkinitcpio")
		initramfsCmd.Stdout = os.Stdout
		initramfsCmd.Stderr = os.Stderr
		initramfsCmd.Run()
	} else {
		initramfsCmd := exec.Command("sudo", "mkinitcpio", "-P")
		initramfsCmd.Stdout = os.Stdout
		initramfsCmd.Stderr = os.Stderr
		initramfsCmd.Run()
	}

	sddmDir := "/usr/share/sddm/themes/hoopoo"
	sddmTemplate := filepath.Join(paths.Hoopoo(), "default", "sddm", "hoopoo", "Main.qml")
	content, _ = os.ReadFile(sddmTemplate)
	sddmContent := strings.ReplaceAll(string(content), "#1a1b26", "#"+bgHex)
	sddmContent = strings.ReplaceAll(sddmContent, "#ffffff", "#"+textHex)
	tmpQml, _ := os.CreateTemp("", "Main.qml")
	os.WriteFile(tmpQml.Name(), []byte(sddmContent), 0644)
	exec.Command("sudo", "cp", tmpQml.Name(), filepath.Join(sddmDir, "Main.qml")).Run()
	os.Remove(tmpQml.Name())

	exec.Command("sudo", "cp", logoPath, filepath.Join(sddmDir, "logo.png")).Run()
	for _, asset := range []string{"bullet.png", "entry.png", "lock.png", "progress_bar.png", "progress_box.png"} {
		exec.Command("sudo", "cp", filepath.Join(stagingDir, asset), filepath.Join(sddmDir, asset)).Run()
	}

	for _, asset := range []string{"entry", "lock"} {
		recolorPNG(filepath.Join(stagingDir, asset+".png"), filepath.Join(stagingDir, asset+"-failed.png"), "#f7768e")
		exec.Command("sudo", "cp", filepath.Join(stagingDir, asset+"-failed.png"), filepath.Join(sddmDir, asset+"-failed.png")).Run()
	}

	exec.Command("sudo", "rm", "-f", filepath.Join(sddmDir, "logo.svg")).Run()
}

func validateHex(hex string) error {
	matched, _ := regexp.MatchString(`^[0-9a-fA-F]{6}$`, hex)
	if !matched {
		return fmt.Errorf("invalid hex color")
	}
	return nil
}

func hexToRGB(hex string) (r, g, b float64) {
	val, _ := strconv.ParseInt(hex[:2], 16, 64)
	r = float64(val) / 255.0
	val, _ = strconv.ParseInt(hex[2:4], 16, 64)
	g = float64(val) / 255.0
	val, _ = strconv.ParseInt(hex[4:6], 16, 64)
	b = float64(val) / 255.0
	return
}

func recolorPNG(input, output, hexColor string) {
	exec.Command("magick", input, "-channel", "RGB", "+level-colors", hexColor+","+hexColor, output).Run()
}
