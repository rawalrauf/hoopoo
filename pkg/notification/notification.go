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
  ReplaceID   string   // Replace existing notification
  Actions     []string // Action buttons (e.g., "default=Open")
}

func Send(opts Options) error {
  _, err := SendWithID(opts)
  return err
}

func SendWithID(opts Options) (string, error) {
  args := append([]string{"--print-id"}, contentArgs(opts)...)

  cmd := exec.Command("notify-send", args...)
  output, err := cmd.CombinedOutput()
  if err != nil {
    return "", fmt.Errorf("%w: %s", err, string(output))
  }

  return strings.TrimSpace(string(output)), nil
}

// SendAndWaitForAction sends a notification with actions and waits for user action
func SendAndWaitForAction(opts Options) (string, error) {
  args := append([]string{"-w"}, contentArgs(opts)...)

  cmd := exec.Command("notify-send", args...)
  output, err := cmd.Output()
  if err != nil {
    return "", fmt.Errorf("%w: %s", err, string(output))
  }

  return strings.TrimSpace(string(output)), nil
}

// contentArgs builds the notify-send arguments shared by all send paths
func contentArgs(opts Options) []string {
  var args []string

  if opts.ReplaceID != "" {
    args = append(args, "--replace-id", opts.ReplaceID)
  }

  if opts.Urgency != "" {
    args = append(args, "-u", opts.Urgency)
  }

  if opts.Icon != "" {
    args = append(args, "-i", opts.Icon)
  }

  for _, action := range opts.Actions {
    args = append(args, "-A", action)
  }

  if opts.Timeout > 0 {
    args = append(args, "-t", fmt.Sprintf("%d", opts.Timeout))
  }

  summary := opts.Headline
  if opts.Glyph != "" {
    summary = fmt.Sprintf("%s    %s", opts.Glyph, opts.Headline)
  }
  args = append(args, summary)

  if opts.Description != "" {
    description := opts.Description
    if opts.Glyph != "" {
      lines := strings.Split(description, "\n")
      for i, line := range lines {
        lines[i] = "      " + line
      }
      description = strings.Join(lines, "\n")
    }
    args = append(args, description)
  }

  if opts.SoundFile != "" {
    exec.Command("systemd-run", "--user", "--no-block", "paplay", opts.SoundFile).Start()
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
