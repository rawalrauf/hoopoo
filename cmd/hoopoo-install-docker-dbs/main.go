package main

// hoopoo:summary=Install one of the supported databases in a Docker container with the suitable development options.
// hoopoo:args=[database...] [--force]
// hoopoo:requires-sudo=true

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func gumConfirm(message string) bool {
	cmd := exec.Command("gum", "confirm", message)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run() == nil
}

func main() {
	options := []string{"MySQL", "PostgreSQL", "Redis", "MongoDB", "MariaDB", "MSSQL"}
	var choices []string
	force := false

	// Parse arguments for --force flag
	args := []string{}
	for _, arg := range os.Args[1:] {
		if arg == "--force" {
			force = true
		} else {
			args = append(args, arg)
		}
	}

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

		// Confirm installation in interactive mode (unless --force)
		if !force {
			dbList := strings.Join(choices, ", ")
			if !gumConfirm(fmt.Sprintf("Install %s?", dbList)) {
				os.Exit(0)
			}
		}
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
		}
	}
}
