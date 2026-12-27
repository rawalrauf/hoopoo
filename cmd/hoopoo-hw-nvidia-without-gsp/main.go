// hoopoo:summary=Detect whether the computer has an NVIDIA GPU without GSP firmware (Maxwell/Pascal/Volta).

package cmd_hw_nvidia_without_gsp

import (
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if hardware.IsNvidiaWithoutGSP() {
    os.Exit(0)
  }
  os.Exit(1)
}
