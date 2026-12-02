package main

// hoopoo:summary=Install a supported development environment.
// hoopoo:name=dev-env
// hoopoo:args=<ruby|node|bun|deno|go|laravel|symfony|php|python|elixir|phoenix|rust|java|kotlin|zig|ocaml|dotnet|clojure|scala|typescript> [--force]
// hoopoo:examples=hoopoo install dev-env ruby | hoopoo install dev-env node
// hoopoo:requires-sudo=true

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func gumConfirm(message string) bool {
	cmd := exec.Command("gum", "confirm", message)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run() == nil
}

func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func installPHP() error {
	fmt.Println("Installing PHP...")
	if err := runCommand("hoopoo", "pkg", "add", "php", "composer", "php-sqlite", "xdebug"); err != nil {
		return err
	}

	// Add Composer to PATH if not already there
	homeDir := os.Getenv("HOME")
	bashrcPath := filepath.Join(homeDir, ".bashrc")
	bashrcContent, _ := os.ReadFile(bashrcPath)
	composerPath := filepath.Join(homeDir, ".config/composer/vendor/bin")

	if !strings.Contains(string(bashrcContent), composerPath) {
		f, err := os.OpenFile(bashrcPath, os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		defer f.Close()

		pathLine := fmt.Sprintf("export PATH=\"$HOME/.config/composer/vendor/bin:$PATH\"\n")
		if _, err := f.WriteString(pathLine); err != nil {
			return err
		}
		fmt.Println("Added Composer global bin directory to PATH.")
	} else {
		fmt.Println("Composer global bin directory already in PATH.")
	}

	// Enable PHP extensions
	phpIniPath := "/etc/php/php.ini"
	extensions := []string{"bcmath", "intl", "iconv", "openssl", "pdo_sqlite", "pdo_mysql"}

	for _, ext := range extensions {
		sedCmd := exec.Command("sudo", "sed", "-i", fmt.Sprintf("s/^;extension=%s/extension=%s/", ext, ext), phpIniPath)
		sedCmd.Run()
	}

	// Enable Xdebug
	xdebugCmd := exec.Command("sudo", "sed", "-i",
		"-e", "s/^;zend_extension=xdebug.so/zend_extension=xdebug.so/",
		"-e", "s/^;xdebug.mode=debug/xdebug.mode=debug/",
		"/etc/php/conf.d/xdebug.ini")
	xdebugCmd.Run()

	return nil
}

func installNode() error {
	fmt.Println("\nInstalling Node.js...\n")
	return runCommand("mise", "use", "--global", "node")
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo install dev-env <ruby|node|bun|deno|go|laravel|symfony|php|python|elixir|phoenix|rust|java|kotlin|zig|ocaml|dotnet|clojure|scala|typescript> [--force]")
		os.Exit(1)
	}

	force := false
	lang := os.Args[1]

	// Check for --force flag
	for _, arg := range os.Args[2:] {
		if arg == "--force" {
			force = true
		}
	}

	// Map language names to friendly display names
	langNames := map[string]string{
		"ruby":       "Ruby on Rails",
		"node":       "Node.js",
		"bun":        "Bun",
		"deno":       "Deno",
		"go":         "Go",
		"php":        "PHP",
		"laravel":    "PHP and Laravel",
		"symfony":    "PHP and Symfony",
		"python":     "Python",
		"elixir":     "Elixir",
		"phoenix":    "Phoenix Framework",
		"rust":       "Rust",
		"java":       "Java",
		"kotlin":     "Kotlin",
		"zig":        "Zig",
		"ocaml":      "OCaml",
		"dotnet":     ".NET",
		"clojure":    "Clojure",
		"scala":      "Scala",
		"typescript": "TypeScript",
	}

	displayName, ok := langNames[lang]
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown language: %s\n", lang)
		os.Exit(1)
	}

	// Confirm installation unless --force is used
	if !force {
		if !gumConfirm(fmt.Sprintf("Install %s development environment?", displayName)) {
			os.Exit(0)
		}
	}

	switch lang {
	case "ruby":
		fmt.Println("\nInstalling Ruby on Rails...\n")
		runCommand("hoopoo", "pkg", "add", "libyaml")
		runCommand("mise", "settings", "add", "ruby.compile", "false")
		runCommand("mise", "settings", "add", "idiomatic_version_file_enable_tools", "ruby")
		runCommand("mise", "use", "--global", "ruby@latest")
		
		homeDir := os.Getenv("HOME")
		gemrcPath := filepath.Join(homeDir, ".gemrc")
		os.WriteFile(gemrcPath, []byte("gem: --no-document\n"), 0644)
		
		runCommand("mise", "x", "ruby", "--", "gem", "install", "rails", "--no-document")
		fmt.Println("\nYou can now run: rails new myproject")

	case "node":
		if err := installNode(); err != nil {
			os.Exit(1)
		}

	case "bun":
		fmt.Println("\nInstalling Bun...\n")
		runCommand("mise", "use", "-g", "bun@latest")

	case "deno":
		fmt.Println("\nInstalling Deno...\n")
		runCommand("mise", "use", "-g", "deno@latest")

	case "go":
		fmt.Println("\nInstalling Go...\n")
		runCommand("mise", "use", "--global", "go@latest")

	case "php":
		fmt.Println("\nInstalling PHP...\n")
		if err := installPHP(); err != nil {
			os.Exit(1)
		}

	case "laravel":
		fmt.Println("\nInstalling PHP and Laravel...\n")
		if err := installPHP(); err != nil {
			os.Exit(1)
		}
		if err := installNode(); err != nil {
			os.Exit(1)
		}
		runCommand("composer", "global", "require", "laravel/installer")
		fmt.Println("\nYou can now run: laravel new myproject")

	case "symfony":
		fmt.Println("\nInstalling PHP and Symfony...\n")
		if err := installPHP(); err != nil {
			os.Exit(1)
		}
		runCommand("hoopoo", "pkg", "add", "symfony-cli")
		fmt.Println("\nYou can now run: symfony new --webapp myproject")

	case "python":
		fmt.Println("\nInstalling Python...\n")
		runCommand("mise", "use", "--global", "python@latest")
		fmt.Println("\nInstalling uv...\n")
		curlCmd := exec.Command("sh", "-c", "curl -fsSL https://astral.sh/uv/install.sh | sh")
		curlCmd.Stdout = os.Stdout
		curlCmd.Stderr = os.Stderr
		curlCmd.Run()

	case "elixir":
		fmt.Println("\nInstalling Elixir...\n")
		runCommand("mise", "use", "--global", "erlang@latest")
		runCommand("mise", "use", "--global", "elixir@latest")
		runCommand("mise", "x", "elixir", "--", "mix", "local.hex", "--force")

	case "phoenix":
		fmt.Println("\nInstalling Phoenix Framework...\n")
		runCommand("mise", "use", "--global", "erlang@latest")
		runCommand("mise", "use", "--global", "elixir@latest")
		runCommand("mise", "x", "elixir", "--", "mix", "local.hex", "--force")
		runCommand("mise", "x", "elixir", "--", "mix", "local.rebar", "--force")
		runCommand("mise", "x", "elixir", "--", "mix", "archive.install", "hex", "phx_new", "--force")
		fmt.Println("\nYou can now run: mix phx.new my_app")

	case "rust":
		fmt.Println("\nInstalling Rust...\n")
		curlCmd := exec.Command("bash", "-c", "curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh -s -- -y")
		curlCmd.Stdout = os.Stdout
		curlCmd.Stderr = os.Stderr
		curlCmd.Stdin = os.Stdin
		curlCmd.Run()

	case "java":
		fmt.Println("\nInstalling Java...\n")
		runCommand("mise", "use", "--global", "java@latest")

	case "kotlin":
		fmt.Println("\nInstalling Kotlin...\n")
		runCommand("mise", "use", "--global", "java@latest")
		runCommand("mise", "use", "--global", "kotlin@latest")

	case "zig":
		fmt.Println("\nInstalling Zig...\n")
		runCommand("mise", "use", "--global", "zig@latest")
		runCommand("mise", "use", "-g", "zls@latest")

	case "ocaml":
		fmt.Println("\nInstalling OCaml...\n")
		curlCmd := exec.Command("bash", "-c", "curl -fsSL https://raw.githubusercontent.com/ocaml/opam/master/shell/install.sh | bash")
		curlCmd.Stdout = os.Stdout
		curlCmd.Stderr = os.Stderr
		curlCmd.Stdin = os.Stdin
		curlCmd.Run()
		
		runCommand("opam", "init", "--yes")
		runCommand("opam", "install", "ocaml-lsp-server", "odoc", "ocamlformat", "utop", "--yes")

	case "dotnet":
		fmt.Println("\nInstalling .NET...\n")
		runCommand("mise", "use", "--global", "dotnet@latest")

	case "clojure":
		fmt.Println("\nInstalling Clojure...\n")
		runCommand("hoopoo", "pkg", "add", "rlwrap")
		runCommand("mise", "use", "--global", "clojure@latest")

	case "scala":
		fmt.Println("\nInstalling Scala...\n")
		runCommand("mise", "use", "--global", "java@latest")
		runCommand("mise", "use", "--global", "scala@latest")
		runCommand("mise", "use", "--global", "scala-cli@latest")

	case "typescript":
		fmt.Println("\nInstalling TypeScript...\n")
		if err := installNode(); err != nil {
			os.Exit(1)
		}
		runCommand("npm", "install", "-g", "typescript")

	default:
		fmt.Fprintf(os.Stderr, "Unknown language: %s\n", lang)
		os.Exit(1)
	}
}
