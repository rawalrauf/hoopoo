// hoopoo:summary=Creates a new Hoopoo migration named after the unix timestamp of the last commit.
// hoopoo:args=[--no-edit] [description]
// hoopoo:examples=hoopoo dev add migration --no-edit | hoopoo dev add migration "switch brave to stable"

package cmd_dev_add_migration

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"hoopoo/pkg/editor"
	"hoopoo/pkg/system/paths"
)

func Run(argv []string) {
	noEdit, description := parseArgs(argv)
	timestamp := getLastCommitTimestamp()
	migrationsDir := filepath.Join(paths.Hoopoo(), "migrations")
	os.MkdirAll(migrationsDir, 0755)

	migrationPath := createMigration(migrationsDir, timestamp, slugify(description))
	if !noEdit {
		openEditor(migrationPath)
	}
	fmt.Println(migrationPath)
}

func parseArgs(argv []string) (bool, string) {
	var noEdit bool
	var parts []string
	for _, arg := range argv {
		if arg == "--no-edit" {
			noEdit = true
		} else {
			parts = append(parts, arg)
		}
	}
	return noEdit, strings.Join(parts, " ")
}

func getLastCommitTimestamp() int64 {
	out, err := exec.Command("git", "-C", paths.Hoopoo(), "log", "-1", "--format=%cd", "--date=unix").Output()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: could not read last commit timestamp\n")
		os.Exit(1)
	}
	ts, _ := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	return ts
}

func slugify(s string) string {
	if s == "" {
		return ""
	}
	slug := regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(s), "-")
	slug = strings.Trim(slug, "-")
	if len(slug) > 50 {
		slug = strings.Trim(slug[:50], "-")
	}
	return slug
}

func createMigration(dir string, timestamp int64, slug string) string {
	base := strconv.FormatInt(timestamp, 10)
	if slug != "" {
		base += "-" + slug
	}

	for i := 1; ; i++ {
		name := base
		if i > 1 {
			name = fmt.Sprintf("%s-%d", base, i)
		}
		path := filepath.Join(dir, name+".sh")
		if f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644); err == nil {
			f.Close()
			return path
		} else if !os.IsExist(err) {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	}
}

func openEditor(path string) {
	cmd := editor.GetDefaultName()
	if info, ok := editor.SupportedEditors[cmd]; ok {
		cmd = info.Command
	}
	c := exec.Command(cmd, path)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	c.Run()
}
