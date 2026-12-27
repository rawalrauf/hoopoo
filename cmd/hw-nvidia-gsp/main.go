// hoopoo:summary=Detect whether the computer has an NVIDIA GPU with GSP firmware (Turing or newer).

package cmd_hw_nvidia_gsp

import (
  "os"

  "hoopoo/pkg/hardware"
)

func Run(argv []string) {
  if hardware.IsNvidiaGSP() {
    os.Exit(0)
  }
  os.Exit(1)
}
