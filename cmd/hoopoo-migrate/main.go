// hoopoo:summary=Run all pending migrations to bring the system in line with the installed version.

package cmd_migrate

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	hoopooPath := paths.Hoopoo()
	stateDir := filepath.Join(paths.State(), "migrations")
	os.MkdirAll(filepath.Join(stateDir, "skipped"), 0755)

	for _, file := range getMigrations(hoopooPath) {
		filename := filepath.Base(file)
		if exists(stateDir, filename) || exists(filepath.Join(stateDir, "skipped"), filename) {
			continue
		}

		name := strings.TrimSuffix(filename, ".sh")
		fmt.Printf("\x1b[32m\nRunning migration (%s)\x1b[0m\n", name)

		if runMigration(file, hoopooPath) != nil {
			if !confirmSkip(name) {
				os.Exit(1)
			}
			os.WriteFile(filepath.Join(stateDir, "skipped", filename), nil, 0644)
		} else {
			os.WriteFile(filepath.Join(stateDir, filename), nil, 0644)
		}
	}
}

func getMigrations(hoopooPath string) []string {
	matches, _ := filepath.Glob(filepath.Join(hoopooPath, "migrations", "*.sh"))
	return matches
}

func exists(dir, filename string) bool {
	_, err := os.Stat(filepath.Join(dir, filename))
	return err == nil
}

func runMigration(path, hoopooPath string) error {
	cmd := exec.Command("bash", path)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), "HOOPOO_PATH="+hoopooPath)
	return cmd.Run()
}

func confirmSkip(name string) bool {
	cmd := exec.Command("gum", "confirm", fmt.Sprintf("Migration %s failed. Skip and continue?", name))
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run() == nil
}
