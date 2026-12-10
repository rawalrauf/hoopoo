// hoopoo:summary=Remove a development environment that was previously installed via hoopoo install dev env.
// hoopoo:args=<ruby|node|bun|deno|typescript|go|php|laravel|symfony|python|elixir|phoenix|zig|rust|java|kotlin|dotnet|ocaml|clojure|scala|dart|clang>
// hoopoo:group=remove
// hoopoo:name=dev env
// hoopoo:requires-sudo=true

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

func gumConfirm(message string) bool {
	cmd := exec.Command("gum", "confirm", message)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run() == nil
}

func isInstalled(lang string) bool {
	switch lang {
	case "node", "bun", "deno", "python", "java", "kotlin", "dart", "ruby", "elixir", "zig", "scala", "clojure", "dotnet", "go":
		// Check mise - must have non-empty output
		cmd := exec.Command("mise", "list", lang)
		output, err := cmd.Output()
		if err != nil {
			return false
		}
		return len(strings.TrimSpace(string(output))) > 0

	case "clang":
		_, err := exec.LookPath("clang")
		return err == nil

	case "rust":
		_, err := exec.LookPath("rustc")
		return err == nil

	case "php":
		_, err := exec.LookPath("php")
		return err == nil

	case "laravel":
		cmd := exec.Command("composer", "global", "show", "laravel/installer")
		return cmd.Run() == nil

	case "symfony":
		_, err := exec.LookPath("symfony")
		return err == nil

	case "ocaml":
		home := os.Getenv("HOME")
		_, err := os.Stat(filepath.Join(home, ".opam"))
		return err == nil

	case "typescript":
		_, err := exec.LookPath("tsc")
		return err == nil

	default:
		return false
	}
}

func main() {
	// --list-installed flag: return space-separated list of installed languages
	if len(os.Args) >= 2 && os.Args[1] == "--list-installed" {
		allLanguages := []string{
			"node", "bun", "deno", "typescript", "python", "java", "go", "rust",
			"php", "laravel", "symfony", "kotlin", "dotnet", "dart", "ruby",
			"elixir", "zig", "scala", "clojure", "ocaml", "clang",
		}

		// Check all languages in parallel for speed
		var wg sync.WaitGroup
		resultCh := make(chan string, len(allLanguages))

		for _, lang := range allLanguages {
			wg.Add(1)
			go func(l string) {
				defer wg.Done()
				if isInstalled(l) {
					resultCh <- l
				}
			}(lang)
		}

		go func() {
			wg.Wait()
			close(resultCh)
		}()

		var installed []string
		for lang := range resultCh {
			installed = append(installed, lang)
		}

		fmt.Println(strings.Join(installed, " "))
		os.Exit(0)
	}

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo remove dev env <ruby|node|bun|deno|typescript|go|php|laravel|symfony|python|elixir|phoenix|zig|rust|java|kotlin|dotnet|ocaml|clojure|scala|dart|clang>")
		os.Exit(1)
	}

	env := os.Args[1]

	// Display name mapping (same as install)
	displayNames := map[string]string{
		"node":       "Node.js",
		"bun":        "Bun",
		"deno":       "Deno",
		"typescript": "TypeScript",
		"python":     "Python",
		"java":       "Java",
		"go":         "Go",
		"rust":       "Rust",
		"php":        "PHP",
		"laravel":    "Laravel",
		"symfony":    "Symfony",
		"kotlin":     "Kotlin",
		"dotnet":     ".NET",
		"dart":       "Dart",
		"ruby":       "Ruby",
		"elixir":     "Elixir",
		"phoenix":    "Phoenix",
		"zig":        "Zig",
		"scala":      "Scala",
		"clojure":    "Clojure",
		"ocaml":      "OCaml",
		"clang":      "Clang/LLVM",
	}

	displayName := displayNames[env]
	if displayName == "" {
		displayName = env
	}

	// Confirm removal
	if !gumConfirm(fmt.Sprintf("Remove %s development environment?", displayName)) {
		os.Exit(0)
	}

	switch env {
	case "ruby":
		fmt.Println("Removing Ruby...\n")
		exec.Command("mise", "uninstall", "ruby", "--all").Run()
		exec.Command("mise", "rm", "-g", "ruby").Run()
		os.Remove(filepath.Join(os.Getenv("HOME"), ".gemrc"))

	case "node":
		fmt.Println("Removing Node.js...\n")
		exec.Command("mise", "uninstall", "node", "--all").Run()
		exec.Command("mise", "rm", "-g", "node").Run()

	case "bun":
		fmt.Println("Removing Bun...\n")
		exec.Command("mise", "uninstall", "bun", "--all").Run()
		exec.Command("mise", "rm", "-g", "bun").Run()

	case "deno":
		fmt.Println("Removing Deno...\n")
		exec.Command("mise", "uninstall", "deno", "--all").Run()
		exec.Command("mise", "rm", "-g", "deno").Run()

	case "go":
		fmt.Println("Removing Go...\n")
		exec.Command("mise", "uninstall", "go", "--all").Run()
		exec.Command("mise", "rm", "-g", "go").Run()

	case "php":
		fmt.Println("Removing PHP...\n")
		exec.Command("sudo", "pacman", "-Rns", "--noconfirm", "php", "composer", "php-sqlite", "xdebug").Run()

	case "laravel":
		fmt.Println("Removing Laravel...\n")
		exec.Command("composer", "global", "remove", "laravel/installer").Run()

	case "symfony":
		fmt.Println("Removing Symfony CLI...\n")
		exec.Command("sudo", "pacman", "-Rns", "--noconfirm", "symfony-cli").Run()

	case "python":
		fmt.Println("Removing Python...\n")
		exec.Command("mise", "uninstall", "python", "--all").Run()
		exec.Command("mise", "rm", "-g", "python").Run()
		home := os.Getenv("HOME")
		os.RemoveAll(filepath.Join(home, ".local/bin/uv"))
		os.RemoveAll(filepath.Join(home, ".local/bin/uvx"))
		os.RemoveAll(filepath.Join(home, ".cargo/bin/uv"))

	case "elixir", "phoenix":
		fmt.Println("Removing Elixir/Erlang...\n")
		exec.Command("mise", "uninstall", "elixir", "--all").Run()
		exec.Command("mise", "uninstall", "erlang", "--all").Run()
		exec.Command("mise", "rm", "-g", "elixir").Run()
		exec.Command("mise", "rm", "-g", "erlang").Run()

	case "zig":
		fmt.Println("Removing Zig...\n")
		exec.Command("mise", "uninstall", "zig", "--all").Run()
		exec.Command("mise", "uninstall", "zls", "--all").Run()
		exec.Command("mise", "rm", "-g", "zig").Run()
		exec.Command("mise", "rm", "-g", "zls").Run()

	case "rust":
		fmt.Println("Removing Rust...\n")
		exec.Command("rustup", "self", "uninstall", "-y").Run()

	case "java":
		fmt.Println("Removing Java...\n")
		exec.Command("mise", "uninstall", "java", "--all").Run()
		exec.Command("mise", "rm", "-g", "java").Run()

	case "dotnet":
		fmt.Println("Removing .NET...\n")
		exec.Command("mise", "uninstall", "dotnet", "--all").Run()
		exec.Command("mise", "rm", "-g", "dotnet").Run()

	case "ocaml":
		fmt.Println("Removing OCaml...\n")
		exec.Command("opam", "switch", "remove", "default", "-y").Run()
		os.RemoveAll(filepath.Join(os.Getenv("HOME"), ".opam"))
		exec.Command("sudo", "rm", "-f", "/usr/local/bin/opam").Run()

	case "clojure":
		fmt.Println("Removing Clojure...\n")
		exec.Command("mise", "uninstall", "clojure", "--all").Run()
		exec.Command("mise", "rm", "-g", "clojure").Run()

	case "scala":
		fmt.Println("Removing Scala...\n")
		exec.Command("mise", "uninstall", "scala", "--all").Run()
		exec.Command("mise", "uninstall", "scala-cli", "--all").Run()
		exec.Command("mise", "rm", "-g", "scala").Run()
		exec.Command("mise", "rm", "-g", "scala-cli").Run()

	case "typescript":
		fmt.Println("Removing TypeScript...\n")
		exec.Command("npm", "uninstall", "-g", "typescript").Run()

	case "kotlin":
		fmt.Println("Removing Kotlin...\n")
		exec.Command("mise", "uninstall", "kotlin", "--all").Run()
		exec.Command("mise", "rm", "-g", "kotlin").Run()

	case "dart":
		fmt.Println("Removing Dart...\n")
		exec.Command("mise", "uninstall", "dart", "--all").Run()
		exec.Command("mise", "rm", "-g", "dart").Run()

	case "clang":
		fmt.Println("Removing Clang/LLVM...\n")
		exec.Command("hoopoo", "pkg", "drop", "clang", "llvm").Run()

	default:
		fmt.Fprintf(os.Stderr, "Unknown environment: %s\n", env)
		os.Exit(1)
	}

	fmt.Println("\nDone!")
}
