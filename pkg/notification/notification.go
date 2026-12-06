// Notification utilities

package notification

import (
  "fmt"
  "os/exec"
  "strings"
)

type Options struct {
  Glyph       string
  Headline    string
  Description string
  Urgency     string
  Icon        string
  Timeout     int
  SoundFile   string
  Actions     []string // Action buttons (e.g., "default=Open")
}

func Send(opts Options) error {
  args := buildArgs(opts)
  
  if opts.SoundFile != "" {
    exec.Command("systemd-run", "--user", "--no-block", "paplay", opts.SoundFile).Start()
  }
  
  cmd := exec.Command("notify-send", args...)
  output, err := cmd.CombinedOutput()
  if err != nil {
    return fmt.Errorf("%w: %s", err, string(output))
  }
  
  return nil
}

// SendAndWaitForAction sends a notification with actions and waits for user action
func SendAndWaitForAction(opts Options) (string, error) {
  args := []string{"-w"}  // Wait for action
  args = append(args, buildArgs(opts)...)
  
  if opts.SoundFile != "" {
    exec.Command("systemd-run", "--user", "--no-block", "paplay", opts.SoundFile).Start()
  }
  
  cmd := exec.Command("notify-send", args...)
  output, err := cmd.Output()
  if err != nil {
    return "", fmt.Errorf("%w: %s", err, string(output))
  }
  
  return strings.TrimSpace(string(output)), nil
}

func buildArgs(opts Options) []string {
  args := []string{}
  
  if opts.Urgency != "" {
    args = append(args, "-u", opts.Urgency)
  }
  
  if opts.Icon != "" {
    args = append(args, "-i", opts.Icon)
  }
  
  if opts.Timeout > 0 {
    args = append(args, "-t", fmt.Sprintf("%d", opts.Timeout))
  }
  
  // Add action buttons
  for _, action := range opts.Actions {
    args = append(args, "-A", action)
  }
  
  // Build summary (headline with optional glyph)
  var summary string
  if opts.Glyph != "" {
    summary = fmt.Sprintf("%s    %s", opts.Glyph, opts.Headline)
  } else {
    summary = opts.Headline
  }
  args = append(args, summary)
  
  // Build description with spacing if glyph is present
  if opts.Description != "" {
    var formattedDescription string
    if opts.Glyph != "" {
      lines := strings.Split(opts.Description, "\n")
      for i, line := range lines {
        lines[i] = "      " + line
      }
      formattedDescription = strings.Join(lines, "\n")
    } else {
      formattedDescription = opts.Description
    }
    args = append(args, formattedDescription)
  }
  
  return args
}

func Dismiss(summary string) error {
  cmd := exec.Command("makoctl", "list")
  output, err := cmd.Output()
  if err != nil {
    return fmt.Errorf("error listing notifications: %w", err)
  }

  lines := strings.Split(string(output), "\n")
  
  for _, line := range lines {
    if strings.Contains(line, summary) {
      // Extract notification ID from line like "Notification 123: ..."
      if strings.HasPrefix(line, "Notification ") {
        parts := strings.Split(line, " ")
        if len(parts) >= 2 {
          notificationID := strings.TrimSuffix(parts[1], ":")
          return exec.Command("makoctl", "dismiss", "-n", notificationID).Run()
        }
      }
    }
  }
  return nil
}

func ReloadMako() error {
  return exec.Command("makoctl", "reload").Run()
}
