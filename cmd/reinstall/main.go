// hoopoo:summary=Reinstall Hoopoo packages, configs, or git source
// hoopoo:args=[all|git|pkgs|configs]
// hoopoo:examples=hoopoo reinstall | hoopoo reinstall configs | hoopoo reinstall pkgs
// hoopoo:requires-sudo=true

package cmd_reinstall

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func Run(argv []string) {
	subcommand := "all"
	if (len(argv)+1) > 1 {
		subcommand = argv[0]
	}

	switch subcommand {
	case "all":
		reinstallAll()
	case "git":
		reinstallGit()
	case "pkgs":
		reinstallPkgs()
	case "configs":
		reinstallConfigs()
	default:
		fmt.Fprintf(os.Stderr, "error: unknown subcommand '%s'\n", subcommand)
		fmt.Fprintf(os.Stderr, "usage: hoopoo reinstall [all|git|pkgs|configs]\n")
		os.Exit(1)
	}
}

func reinstallAll() {
	fmt.Println("This will reinstall all default Hoopoo packages and reset all default configs.")
	fmt.Println("Warning: All user changes to configs will be lost.\n")

	cmd := exec.Command("gum", "confirm", "Are you sure you want to reinstall and lose all config changes?")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		os.Exit(0)
	}

	reinstallGit()
	reinstallPkgs()
	reinstallConfigs()

	cmd = exec.Command("gum", "confirm", "System has been reinstalled. Reboot?")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err == nil {
		exec.Command("hoopoo", "system", "reboot").Run()
	}
}

func reinstallGit() {
	fmt.Println("Reinstalling Hoopoo source from git...")

	hoopooPath := os.Getenv("HOOPOO_PATH")
	if hoopooPath == "" {
		hoopooPath = filepath.Join(os.Getenv("HOME"), ".local", "share", "hoopoo")
	}

	newPath := filepath.Join(os.Getenv("HOME"), ".local", "share", "hoopoo-new")
	oldPath := filepath.Join(os.Getenv("HOME"), ".local", "share", "hoopoo-old")

	// Clone fresh copy
	cmd := exec.Command("git", "clone", "--depth=1", "--branch", "master",
		"https://github.com/rawalrauf/hoopoo.git", newPath)
	cmd.Stdout = nil // silent
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to clone git repo: %v\n", err)
		os.Exit(1)
	}

	// Move old to backup
	if err := os.Rename(hoopooPath, oldPath); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to backup old installation: %v\n", err)
		os.Exit(1)
	}

	// Move new to production
	if err := os.Rename(newPath, hoopooPath); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to move new installation: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Git source reinstalled successfully")
}

func reinstallPkgs() {
	fmt.Println("Reinstalling default Hoopoo packages...")

	// Refresh pacman mirrors
	if err := exec.Command("hoopoo", "refresh", "pacman").Run(); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to refresh pacman mirrors: %v\n", err)
	}

	// Downgrade packages to stable
	fmt.Println("Downgrading packages to stable...")
	cmd := exec.Command("sudo", "pacman", "-Suu", "--noconfirm")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to downgrade packages: %v\n", err)
		os.Exit(1)
	}

	// Read package list
	hoopooPath := os.Getenv("HOOPOO_PATH")
	if hoopooPath == "" {
		hoopooPath = filepath.Join(os.Getenv("HOME"), ".local", "share", "hoopoo")
	}
	pkgFile := filepath.Join(hoopooPath, "install", "hoopoo-base.packages")

	file, err := os.Open(pkgFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to read package list: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	var packages []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		packages = append(packages, line)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to read package list: %v\n", err)
		os.Exit(1)
	}

	// Install all packages
	fmt.Printf("Installing %d packages...\n", len(packages))
	args := []string{"pacman", "-Syu", "--noconfirm", "--needed"}
	args = append(args, packages...)
	cmd = exec.Command("sudo", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to install packages: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Packages reinstalled successfully")
}

func reinstallConfigs() {
	if os.Geteuid() == 0 {
		fmt.Fprintln(os.Stderr, "error: this script should not be run as root")
		os.Exit(1)
	}

	fmt.Println("Resetting all Hoopoo configs...")

	hoopooPath := os.Getenv("HOOPOO_PATH")
	if hoopooPath == "" {
		hoopooPath = filepath.Join(os.Getenv("HOME"), ".local", "share", "hoopoo")
	}

	configSrc := filepath.Join(hoopooPath, "config")
	configDst := filepath.Join(os.Getenv("HOME"), ".config")

	// Copy config directory
	cmd := exec.Command("cp", "-R", configSrc+"/.", configDst+"/")
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to copy configs: %v\n", err)
		os.Exit(1)
	}

	// Copy bashrc
	bashrcSrc := filepath.Join(hoopooPath, "default", "bashrc")
	bashrcDst := filepath.Join(os.Getenv("HOME"), ".bashrc")
	if err := exec.Command("cp", bashrcSrc, bashrcDst).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to copy bashrc: %v\n", err)
		os.Exit(1)
	}

	// Set bash_profile
	bashProfile := filepath.Join(os.Getenv("HOME"), ".bash_profile")
	content := "[[ -f ~/.bashrc ]] && . ~/.bashrc\n"
	if err := os.WriteFile(bashProfile, []byte(content), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to write bash_profile: %v\n", err)
		os.Exit(1)
	}

	// Run theme setup
	themeScript := filepath.Join(hoopooPath, "install", "config", "theme.sh")
	if err := exec.Command("bash", themeScript).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "warning: theme setup failed: %v\n", err)
	}

	// Refresh limine and plymouth
	exec.Command("hoopoo", "refresh", "limine").Run()
	exec.Command("hoopoo", "refresh", "plymouth").Run()

	fmt.Println("Configs reset successfully")
}
