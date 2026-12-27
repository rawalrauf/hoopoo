// hoopoo:summary=Install an npx wrapper for a given npm package.
// hoopoo:args=<package> [command-name]

package cmd_npx_install

import (
	"fmt"
	"os"
	"path/filepath"
)

func Run(argv []string) {
	if (len(argv)+1) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: hoopoo npx install <package> [command-name]")
		os.Exit(1)
	}

	pkg := argv[0]
	command := pkg
	if (len(argv)+1) > 2 {
		command = argv[1]
	}

	homeDir, _ := os.UserHomeDir()
	binDir := filepath.Join(homeDir, ".local/bin")
	os.MkdirAll(binDir, 0755)

	wrapperPath := filepath.Join(binDir, command)
	content := fmt.Sprintf(`#!/bin/bash
package="%s"
command="%s"

if ! node_root="$(mise where node@latest 2>/dev/null)"; then
  mise use -g node@latest >/dev/null
  node_root="$(mise where node@latest)"
fi

node_bin="$node_root/bin/node"
npx_bin="$node_root/bin/npx"

ensure_bin_runtime() {
  local bin_path=$1
  local shebang

  IFS= read -r shebang < "$bin_path"

  if [[ $shebang == "#!"*"/bun"* || $shebang == "#!"*"/env bun"* ]]; then
    if hoopoo cmd missing bun; then
      echo "Installing bun runtime for $package..."
      hoopoo pkg add bun
      hash -r
    fi
  fi
}

exec_package_bin() {
  local package_bin_path=$1
  shift

  if [[ -n $package_bin_path ]]; then
    ensure_bin_runtime "$package_bin_path"
    PATH="$node_root/bin:$PATH" exec "$package_bin_path" "$@"
  fi
}

# Resolve the package bin inside npx, then run it with node@latest available for node shebangs.
# Some wrappers are aliases, e.g. playwright-cli wraps the playwright bin.
"$node_bin" "$npx_bin" --yes --prefer-online --package "$package" -- true

package_bin_path=$("$node_bin" "$npx_bin" --yes --package "$package" -- which "$package" 2>/dev/null)
exec_package_bin "$package_bin_path" "$@"

# Scoped packages like @openai/codex expose an unscoped bin like codex.
package_bin_path=$("$node_bin" "$npx_bin" --yes --package "$package" -- which "$command" 2>/dev/null)
exec_package_bin "$package_bin_path" "$@"

echo "Could not resolve npm bin for $package / $command" >&2
exit 127
`, pkg, command)

	if err := os.WriteFile(wrapperPath, []byte(content), 0755); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
