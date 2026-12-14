// hoopoo:summary=Display a "Done!" or "Failed!" message and wait for user to press Enter.
// hoopoo:args=[exit-code]

package main

import (
  "bufio"
  "fmt"
  "os"
  "strconv"
  "time"
)

func main() {
  code := 0
  if len(os.Args) > 1 {
    if c, err := strconv.Atoi(os.Args[1]); err == nil {
      code = c
    }
  }

  // Open /dev/tty - if it fails, no terminal available, exit silently
  tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
  if err != nil {
    os.Exit(0)
  }
  defer tty.Close()

  // Drain queued tty bytes (gum 2.0 leaves query replies)
  buf := make([]byte, 1)
  for {
    // Try to read with 100ms timeout
    tty.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
    _, err := tty.Read(buf)
    if err != nil {
      // Timeout or error means no more data
      break
    }
    // Got data, keep draining
  }
  // Clear any deadline for the actual wait
  tty.SetReadDeadline(time.Time{})

  // Print message to tty
  if code == 0 {
    fmt.Fprint(tty, "\n\033[32m● \033[0mDone! Press Enter to close...")
  } else {
    fmt.Fprintf(tty, "\n\033[31m● \033[0mFailed (exit code %d)! Press Enter to close...", code)
  }

  // Wait for Enter key (canonical mode - reads until newline)
  reader := bufio.NewReader(tty)
  reader.ReadString('\n')
}
