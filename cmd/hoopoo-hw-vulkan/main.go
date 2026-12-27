// hoopoo:summary=Detect whether Vulkan is available.

package cmd_hw_vulkan

import (
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if hardware.HasVulkan() {
    os.Exit(0)
  }
  os.Exit(1)
}
