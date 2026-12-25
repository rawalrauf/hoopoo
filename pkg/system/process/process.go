// Process utilities

package process

import (
  "os"
  "os/exec"
  "strconv"
  "strings"
  "syscall"
)

// sigRTMIN is the first realtime signal as reported by glibc (signals 32 and
// 33 are reserved for NPTL). Used to resolve "RTMIN+n" to an absolute signal.
const sigRTMIN = 34

// rtSignalOffset resolves "RTMIN+n" / "SIGRTMIN+n" to its offset n.
func rtSignalOffset(signal string) (int, bool) {
  name := strings.TrimPrefix(strings.ToUpper(signal), "SIG")
  if !strings.HasPrefix(name, "RTMIN+") {
    return 0, false
  }
  offset, err := strconv.Atoi(strings.TrimPrefix(name, "RTMIN+"))
  if err != nil || offset < 0 || offset > 30 {
    return 0, false
  }
  return offset, true
}

// hasSignalHandler reports whether pid has a handler installed for signum,
// using the SigCgt bitmask from /proc/<pid>/status.
func hasSignalHandler(pid, signum int) bool {
  if signum < 1 || signum > 64 {
    return false
  }
  data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/status")
  if err != nil {
    return false
  }
  for _, line := range strings.Split(string(data), "\n") {
    if !strings.HasPrefix(line, "SigCgt:") {
      continue
    }
    mask, err := strconv.ParseUint(strings.TrimSpace(strings.TrimPrefix(line, "SigCgt:")), 16, 64)
    if err != nil {
      return false
    }
    return mask&(1<<uint(signum-1)) != 0
  }
  return false
}

// sendRT delivers a realtime signal to processes matching matchArgs (passed to
// pgrep). Processes without a handler installed are skipped: the default action
// for realtime signals is termination, which would kill a still-starting
// process before it can register its handler.
func sendRT(signum int, matchArgs []string) error {
  out, err := exec.Command("pgrep", matchArgs...).Output()
  if err != nil {
    return err
  }
  for _, field := range strings.Fields(string(out)) {
    pid, err := strconv.Atoi(field)
    if err != nil || !hasSignalHandler(pid, signum) {
      continue
    }
    syscall.Kill(pid, syscall.Signal(signum))
  }
  return nil
}

// IsRunning checks if a process with the given name is running (exact match)
func IsRunning(name string) bool {
  return exec.Command("pgrep", "-x", name).Run() == nil
}

// IsRunningByPattern checks if a process matching a pattern is running
func IsRunningByPattern(pattern string) bool {
  return exec.Command("pgrep", "-f", pattern).Run() == nil
}

// IsRunningByName checks if a process with name in title/args is running
func IsRunningByName(name string) bool {
  return exec.Command("pgrep", "-f", name).Run() == nil
}

// Kill terminates a process by name (exact match)
func Kill(name string) error {
  return exec.Command("pkill", "-x", name).Run()
}

// KillByPattern terminates processes matching a pattern
func KillByPattern(pattern string) error {
  return exec.Command("pkill", "-SIGINT", "-f", pattern).Run()
}

// KillByName terminates processes with name in title/args
func KillByName(name string) error {
  return exec.Command("pkill", "-f", name).Run()
}

// KillForce force terminates a process by name (exact match)
func KillForce(name string) error {
  return exec.Command("pkill", "-9", "-x", name).Run()
}

// KillForceByPattern force terminates processes matching a pattern
func KillForceByPattern(pattern string) error {
  return exec.Command("pkill", "-9", "-f", pattern).Run()
}

// Start starts a process with given args in background
func Start(name string, args ...string) error {
  cmd := exec.Command(name, args...)
  return cmd.Start()
}

// SendSignal sends a signal to a process (exact name match).
// Realtime signals (RTMIN+n) are only delivered to processes that have a
// handler installed, so a still-starting process is never killed.
func SendSignal(signal, name string) error {
  if offset, ok := rtSignalOffset(signal); ok {
    return sendRT(sigRTMIN+offset, []string{"-x", name})
  }
  return exec.Command("pkill", "-"+signal, "-x", name).Run()
}

// SendSignalPattern sends a signal to processes matching a pattern.
// Realtime signals are guarded the same way as SendSignal.
func SendSignalPattern(signal, pattern string) error {
	if offset, ok := rtSignalOffset(signal); ok {
		return sendRT(sigRTMIN+offset, []string{"-f", pattern})
	}
	return exec.Command("pkill", "-"+signal, "-f", pattern).Run()
}

// GetPIDs returns all PIDs for processes matching name (exact match)
func GetPIDs(name string) []int {
	out, err := exec.Command("pgrep", "-x", name).Output()
	if err != nil {
		return nil
	}
	
	var pids []int
	for _, field := range strings.Fields(string(out)) {
		if pid, err := strconv.Atoi(field); err == nil {
			pids = append(pids, pid)
		}
	}
	return pids
}

// GetChildPIDs returns all child PIDs for a given parent PID
func GetChildPIDs(parentPID int) []int {
	out, err := exec.Command("pgrep", "-P", strconv.Itoa(parentPID)).Output()
	if err != nil {
		return nil
	}
	
	var pids []int
	for _, field := range strings.Fields(string(out)) {
		if pid, err := strconv.Atoi(field); err == nil {
			pids = append(pids, pid)
		}
	}
	return pids
}
