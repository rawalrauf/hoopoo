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

const (
	// EnvFileName is the name of the Hoopoo environment configuration file
	EnvFileName = "90-hoopoo.conf"
)

// Get returns the value of an environment variable
// Uses a hybrid approach for speed:
// 1. If process env matches file → fast path (no systemctl call)
// 2. If different (stale process) → query systemd (accurate but slower)
func Get(key string) string {
	envValue := os.Getenv(key)
	fileValue := readFromEnvFile(key)

	// Fast path: values match (99% of cases)
	if envValue == fileValue {
		return envValue
	}

	// Slow path: values differ, query systemd for accurate value
	return getFromSystemctl(key)
}

// Set updates an environment variable in both environment.d and systemd
func Set(key, value string) error {
	// Update persistent file
	if err := updateEnvFile(key, value); err != nil {
		return err
	}

	// Update systemd for immediate effect
	cmd := exec.Command("systemctl", "--user", "set-environment", fmt.Sprintf("%s=%s", key, value))
	return cmd.Run()
}

// SetMultiple updates multiple environment variables at once
func SetMultiple(vars map[string]string) error {
	// Update persistent file
	if err := updateEnvFileMultiple(vars); err != nil {
		return err
	}

	// Update systemd for immediate effect
	for key, value := range vars {
		cmd := exec.Command("systemctl", "--user", "set-environment", fmt.Sprintf("%s=%s", key, value))
		cmd.Run() // Continue on errors
	}

	return nil
}

// envFilePath returns the full path to the Hoopoo environment config file
func envFilePath() string {
	return filepath.Join(paths.UserConfig(), "environment.d", EnvFileName)
}

// readFromEnvFile reads a variable from the environment.d config file
func readFromEnvFile(key string) string {
	data, err := os.ReadFile(envFilePath())
	if err != nil {
		return ""
	}

	return parseEnvValue(string(data), key)
}

// getFromSystemctl queries systemd user environment (slow but authoritative)
func getFromSystemctl(key string) string {
	cmd := exec.Command("systemctl", "--user", "show-environment")
	output, err := cmd.Output()
	if err != nil {
		return os.Getenv(key)
	}

	if value := parseEnvValue(string(output), key); value != "" {
		return value
	}

	return os.Getenv(key)
}

// parseEnvValue extracts a key's value from KEY=VALUE formatted lines
func parseEnvValue(content, key string) string {
	prefix := key + "="
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, prefix) {
			return strings.TrimPrefix(line, prefix)
		}
	}
	return ""
}

// updateEnvFile updates a single environment variable in the config file
func updateEnvFile(key, value string) error {
	return updateEnvFileMultiple(map[string]string{key: value})
}

// updateEnvFileMultiple updates multiple environment variables in the config file
func updateEnvFileMultiple(newVars map[string]string) error {
	filePath := envFilePath()
	os.MkdirAll(filepath.Dir(filePath), 0755)

	// Read existing vars
	vars := make(map[string]string)
	if data, err := os.ReadFile(filePath); err == nil {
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

	// Write back with header
	var content strings.Builder
	content.WriteString("# Hoopoo environment variables - managed by Hoopoo\n")
	content.WriteString("# Changes take effect for new processes immediately\n")
	content.WriteString("# Changes persist across reboots\n\n")

	for k, v := range vars {
		content.WriteString(fmt.Sprintf("%s=%s\n", k, v))
	}

	return os.WriteFile(filePath, []byte(content.String()), 0644)
}

