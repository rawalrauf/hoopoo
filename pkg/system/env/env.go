// Environment variable management
package env

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"hoopoo/pkg/system/paths"
)

// Get returns the value of an environment variable
func Get(key string) string {
	return os.Getenv(key)
}

// Set updates an environment variable in both environment.d and systemd
func Set(key, value string) error {
	// 1. Update environment.d file (persistent across reboots)
	if err := updateEnvFile(key, value); err != nil {
		return err
	}

	// 2. Update systemd user environment (immediate for new processes)
	cmd := exec.Command("systemctl", "--user", "set-environment", fmt.Sprintf("%s=%s", key, value))
	return cmd.Run()
}

// SetMultiple updates multiple environment variables at once
func SetMultiple(vars map[string]string) error {
	// 1. Update environment.d file
	if err := updateEnvFileMultiple(vars); err != nil {
		return err
	}

	// 2. Update systemd
	for key, value := range vars {
		cmd := exec.Command("systemctl", "--user", "set-environment", fmt.Sprintf("%s=%s", key, value))
		cmd.Run() // Ignore individual errors
	}

	return nil
}

// updateEnvFile updates a single environment variable in the config file
func updateEnvFile(key, value string) error {
	return updateEnvFileMultiple(map[string]string{key: value})
}

// updateEnvFileMultiple updates multiple environment variables in the config file
func updateEnvFileMultiple(newVars map[string]string) error {
	envFile := filepath.Join(paths.UserConfig(), "environment.d", "90-hoopoo.conf")
	os.MkdirAll(filepath.Dir(envFile), 0755)

	// Read existing vars
	vars := make(map[string]string)
	if data, err := os.ReadFile(envFile); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				vars[parts[0]] = parts[1]
			}
		}
	}

	// Merge new vars
	for k, v := range newVars {
		vars[k] = v
	}

	// Write back
	var content strings.Builder
	content.WriteString("# Hoopoo environment variables - managed by Hoopoo\n")
	content.WriteString("# Changes take effect for new processes immediately\n")
	content.WriteString("# Changes persist across reboots\n\n")

	for k, v := range vars {
		content.WriteString(fmt.Sprintf("%s=%s\n", k, v))
	}

	return os.WriteFile(envFile, []byte(content.String()), 0644)
}
