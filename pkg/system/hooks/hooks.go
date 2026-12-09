// Hook execution utilities

package hooks

import (
  "os/exec"
  "path/filepath"

  "hoopoo/pkg/system/paths"
)

func Run(hookName string, args ...string) error {
  hookArgs := append([]string{"hook", hookName}, args...)
  return exec.Command("hoopoo", hookArgs...).Run()
}
