// hoopoo:summary=Install one of the supported databases in a Docker container with the suitable development options.
// hoopoo:args=[database...] [--force]
// hoopoo:requires-sudo=true

package cmd_install_docker_dbs

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hoopoo/pkg/system/paths"
)

func createDockerDesktopFile() error {
	desktopDir := paths.UserApplications()
	iconsDir := filepath.Join(os.Getenv("HOME"), ".local/share/icons/hicolor/512x512@2/apps")
	hoopooIconsDir := filepath.Join(paths.Hoopoo(), "applications/icons")

	if err := os.MkdirAll(desktopDir, 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(iconsDir, 0755); err != nil {
		return err
	}

	iconSrc := filepath.Join(hoopooIconsDir, "org.hoopoo.docker.tile.png")
	iconDst := filepath.Join(iconsDir, "org.hoopoo.docker.tile.png")
	
	iconData, err := os.ReadFile(iconSrc)
	if err != nil {
		return fmt.Errorf("failed to read icon: %v", err)
	}
	if err := os.WriteFile(iconDst, iconData, 0644); err != nil {
		return fmt.Errorf("failed to copy icon: %v", err)
	}

	desktopFile := filepath.Join(desktopDir, "org.hoopoo.docker.tile.desktop")
	content := `[Desktop Entry]
Version=1.0
Name=Docker
Comment=Docker
Exec=hoopoo launch tui --app-id=org.hoopoo.docker.tile --title="Docker" hoopoo launch docker-tui
Terminal=false
Type=Application
Icon=org.hoopoo.docker.tile
StartupNotify=true
`

	if err := os.WriteFile(desktopFile, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write desktop file: %v", err)
	}

	exec.Command("gtk-update-icon-cache", "-f", "-t", filepath.Join(os.Getenv("HOME"), ".local/share/icons/hicolor")).Run()
	exec.Command("update-desktop-database", desktopDir).Run()

	return nil
}

func Run(argv []string) {
	options := []string{"MySQL", "PostgreSQL", "Redis", "MongoDB", "MariaDB", "MSSQL"}
	var choices []string

	// Parse arguments
	args := argv

	if len(args) < 1 {
		// Interactive mode with gum
		gumCmd := exec.Command("gum", "choose", "--header", "Select database (return to install, esc to cancel)")
		for _, opt := range options {
			gumCmd.Args = append(gumCmd.Args, opt)
		}
		gumCmd.Stderr = os.Stderr
		output, err := gumCmd.Output()
		if err != nil {
			os.Exit(0)
		}
		choicesStr := strings.TrimSpace(string(output))
		if choicesStr == "" {
			fmt.Println("No databases selected for installation.")
			os.Exit(0)
		}
		choices = strings.Split(choicesStr, "\n")
	} else {
		// Non-interactive mode
		choices = args
	}

	if len(choices) == 0 {
		fmt.Println("No databases selected for installation.")
		os.Exit(0)
	}

	for _, db := range choices {
		db = strings.TrimSpace(db)
		if db == "" {
			continue
		}

		fmt.Printf("Installing %s...\n", db)

		var dockerArgs []string
		switch db {
		case "MySQL":
			dockerArgs = []string{
				"run", "-d", "--restart", "unless-stopped",
				"-p", "127.0.0.1:3306:3306",
				"--name=mysql8",
				"-e", "MYSQL_ROOT_PASSWORD=",
				"-e", "MYSQL_ALLOW_EMPTY_PASSWORD=true",
				"mysql:8.4",
			}
		case "PostgreSQL":
			dockerArgs = []string{
				"run", "-d", "--restart", "unless-stopped",
				"-p", "127.0.0.1:5432:5432",
				"--name=postgres18",
				"-e", "POSTGRES_HOST_AUTH_METHOD=trust",
				"postgres:18",
			}
		case "MariaDB":
			dockerArgs = []string{
				"run", "-d", "--restart", "unless-stopped",
				"-p", "127.0.0.1:3306:3306",
				"--name=mariadb11",
				"-e", "MARIADB_ROOT_PASSWORD=",
				"-e", "MARIADB_ALLOW_EMPTY_ROOT_PASSWORD=true",
				"mariadb:11.8",
			}
		case "Redis":
			dockerArgs = []string{
				"run", "-d", "--restart", "unless-stopped",
				"-p", "127.0.0.1:6379:6379",
				"--name=redis",
				"redis:7",
			}
		case "MongoDB":
			dockerArgs = []string{
				"run", "-d", "--restart", "unless-stopped",
				"-p", "127.0.0.1:27017:27017",
				"--name", "mongodb",
				"-e", "MONGO_INITDB_ROOT_USERNAME=admin",
				"-e", "MONGO_INITDB_ROOT_PASSWORD=admin123",
				"mongo:noble",
			}
		case "MSSQL":
			dockerArgs = []string{
				"run", "-d", "--restart", "unless-stopped",
				"-p", "127.0.0.1:1433:1433",
				"--name", "mssql",
				"-e", "MSSQL_PID=Developer",
				"-e", "ACCEPT_EULA=Y",
				"-e", "MSSQL_SA_PASSWORD=@dmin123",
				"mcr.microsoft.com/mssql/server:2022-CU12-ubuntu-22.04",
			}
		default:
			fmt.Fprintf(os.Stderr, "Unknown database: %s\n", db)
			continue
		}

		cmd := exec.Command("sudo", append([]string{"docker"}, dockerArgs...)...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to install %s: %v\n", db, err)
			os.Exit(1)
		}
	}

	if err := createDockerDesktopFile(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to create Docker desktop file: %v\n", err)
	}
}
