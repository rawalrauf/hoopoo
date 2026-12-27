// hoopoo:summary=Preview a Plymouth boot screen with custom colors and logo
// hoopoo:args=<background-hex> <text-hex> <path-to-logo.png> <output-path>
// hoopoo:examples=hoopoo plymouth preview '#1d2021' '#ebdbb2' ~/.config/hoopoo/current/theme/plymouth/logo.png /tmp/plymouth-preview.png

package cmd_plymouth_preview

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
	if (len(argv)+1) != 5 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo plymouth preview <background-hex> <text-hex> <path-to-logo.png> <output-path>")
		os.Exit(1)
	}

	bgHex := strings.TrimPrefix(argv[0], "#")
	textHex := strings.TrimPrefix(argv[1], "#")
	logoPath := argv[2]
	outputPath := argv[3]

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

	stagingDir, _ := os.MkdirTemp("", "plymouth-preview-")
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

	for _, asset := range []string{"bullet.png", "entry.png", "lock.png"} {
		recolorPNG(filepath.Join(stagingDir, asset), filepath.Join(stagingDir, asset), "#"+textHex)
	}

	canvasW := 1920
	canvasH := 1080

	logoW := getDimension(filepath.Join(stagingDir, "logo.png"), 'w')
	logoH := getDimension(filepath.Join(stagingDir, "logo.png"), 'h')
	entryW := getDimension(filepath.Join(stagingDir, "entry.png"), 'w')
	entryH := getDimension(filepath.Join(stagingDir, "entry.png"), 'h')

	lockH := int(float64(entryH) * 0.8)
	lockW := int(84 * lockH / 96)

	logoX := (canvasW - logoW) / 2
	logoY := (canvasH - logoH) / 2
	entryX := (canvasW - entryW) / 2
	entryY := logoY + logoH + 40
	lockX := entryX - lockW - 15
	lockY := entryY + entryH/2 - lockH/2
	bulletY := entryY + entryH/2 - 4

	args := []string{
		"-size", fmt.Sprintf("%dx%d", canvasW, canvasH),
		fmt.Sprintf("xc:#%s", bgHex),
		filepath.Join(stagingDir, "logo.png"),
		"-geometry", fmt.Sprintf("+%d+%d", logoX, logoY),
		"-composite",
		filepath.Join(stagingDir, "entry.png"),
		"-geometry", fmt.Sprintf("+%d+%d", entryX, entryY),
		"-composite",
		"(", filepath.Join(stagingDir, "lock.png"),
		"-resize", fmt.Sprintf("%dx%d", lockW, lockH), ")",
		"-geometry", fmt.Sprintf("+%d+%d", lockX, lockY),
		"-composite",
	}

	for i := 0; i < 4; i++ {
		bx := entryX + 20 + i*12
		args = append(args,
			"(", filepath.Join(stagingDir, "bullet.png"),
			"-resize", "7x7", ")",
			"-geometry", fmt.Sprintf("+%d+%d", bx, bulletY),
			"-composite",
		)
	}

	args = append(args, outputPath)

	cmd := exec.Command("magick", args...)
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to composite image: %v\n", err)
		os.Exit(1)
	}

	exec.Command("imv", "-f", outputPath).Run()
}

func validateHex(hex string) error {
	matched, _ := regexp.MatchString(`^[0-9a-fA-F]{6}$`, hex)
	if !matched {
		return fmt.Errorf("invalid hex color")
	}
	return nil
}

func recolorPNG(input, output, hexColor string) {
	exec.Command("magick", input, "-channel", "RGB", "+level-colors", hexColor+","+hexColor, output).Run()
}

func getDimension(file string, dimension rune) int {
	format := "%w"
	if dimension == 'h' {
		format = "%h"
	}
	out, err := exec.Command("magick", "identify", "-format", format, file).Output()
	if err != nil {
		return 0
	}
	val, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return val
}
