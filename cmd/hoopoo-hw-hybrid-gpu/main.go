// hoopoo:summary=Detect whether the system has an active hybrid GPU configuration

package cmd_hw_hybrid_gpu

import (
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if hardware.IsHybridGPU() {
    os.Exit(0)
  }
  os.Exit(1)
}
