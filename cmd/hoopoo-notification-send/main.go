// hoopoo:summary=Send a desktop notification
// hoopoo:args=<headline> [description] [options]
// hoopoo:examples=hoopoo notification send -g "󰔛" "Reminder" "5 minutes are up" -u critical

package main

import (
  "fmt"
  "os"

  "hoopoo/pkg/notification"
  "hoopoo/pkg/notification/progress"
)

func main() {
  if len(os.Args) < 2 {
    fmt.Fprintln(os.Stderr, "Usage: hoopoo notification send [options] <headline> [description]")
    fmt.Fprintln(os.Stderr, "Options:")
    fmt.Fprintln(os.Stderr, "  -g <glyph>         Icon glyph to show before headline")
    fmt.Fprintln(os.Stderr, "  -u <urgency>       Urgency level (low, normal, critical)")
    fmt.Fprintln(os.Stderr, "  -i <icon>          Icon name or path")
    fmt.Fprintln(os.Stderr, "  -t <timeout>       Timeout in milliseconds (0 for persistent)")
    fmt.Fprintln(os.Stderr, "  -s <sound>         Play sound file with notification")
    fmt.Fprintln(os.Stderr, "  -p <percent>       Progress bar (0-100); with -r updates in place")
    fmt.Fprintln(os.Stderr, "  -r <id>            Replace existing notification by ID")
    fmt.Fprintln(os.Stderr, "  -A <action>        Action button (e.g. 'default=Open')")
    fmt.Fprintln(os.Stderr, "  -w                 Wait for action response")
    fmt.Fprintln(os.Stderr, "  --print-id         Print notification ID")
    fmt.Fprintln(os.Stderr, "  --restore-progress Restore all minimized progress notifications")
    os.Exit(1)
  }

  var positional []string
  glyph := ""
  urgency := ""
  icon := ""
  timeout := 0
  soundFile := ""
  waitForAction := false
  printID := false
  restoreProgress := false
  progressPercent := -1
  replaceID := ""
  var actions []string

  i := 1
  for i < len(os.Args) {
    arg := os.Args[i]

    if arg == "-g" && i+1 < len(os.Args) {
      glyph = os.Args[i+1]
      i += 2
      continue
    }

    if arg == "-u" && i+1 < len(os.Args) {
      urgency = os.Args[i+1]
      i += 2
      continue
    }

    if arg == "-i" && i+1 < len(os.Args) {
      icon = os.Args[i+1]
      i += 2
      continue
    }

    if arg == "-t" && i+1 < len(os.Args) {
      fmt.Sscanf(os.Args[i+1], "%d", &timeout)
      i += 2
      continue
    }

    if arg == "-s" && i+1 < len(os.Args) {
      soundFile = os.Args[i+1]
      i += 2
      continue
    }

    if arg == "-p" && i+1 < len(os.Args) {
      fmt.Sscanf(os.Args[i+1], "%d", &progressPercent)
      i += 2
      continue
    }

    if arg == "-r" && i+1 < len(os.Args) {
      replaceID = os.Args[i+1]
      i += 2
      continue
    }

    if arg == "-w" {
      waitForAction = true
      i++
      continue
    }

    if arg == "--print-id" {
      printID = true
      i++
      continue
    }

    if arg == "--restore-progress" {
      restoreProgress = true
      i++
      continue
    }

    if arg == "-A" && i+1 < len(os.Args) {
      actions = append(actions, os.Args[i+1])
      waitForAction = true // Auto-enable wait when actions are present
      i += 2
      continue
    }

    if len(arg) > 0 && arg[0] != '-' {
      positional = append(positional, arg)
      i++
      continue
    }

    i++
  }

  if restoreProgress {
    if err := progress.RestoreAll(); err != nil {
      fmt.Fprintf(os.Stderr, "Error restoring progress notifications: %v\n", err)
      os.Exit(1)
    }
    return
  }

  if len(positional) < 1 {
    fmt.Fprintln(os.Stderr, "Error: headline is required")
    os.Exit(1)
  }

  headline := positional[0]
  description := ""
  if len(positional) >= 2 {
    description = positional[1]
  }

  // Progress notifications are owned entirely by the progress package
  if progressPercent >= 0 {
    if replaceID != "" {
      id, err := progress.SendProgressUpdate(replaceID, glyph, icon, headline, progressPercent)
      if err != nil {
        fmt.Fprintf(os.Stderr, "Error updating progress: %v\n", err)
        os.Exit(1)
      }
      fmt.Println(id)
      return
    }

    id, err := progress.StartProgress(glyph, icon, headline)
    if err != nil {
      fmt.Fprintf(os.Stderr, "Error starting progress: %v\n", err)
      os.Exit(1)
    }
    fmt.Println(id)
    return
  }

  opts := notification.Options{
    Glyph:       glyph,
    Headline:    headline,
    Description: description,
    Urgency:     urgency,
    Icon:        icon,
    Timeout:     timeout,
    SoundFile:   soundFile,
    ReplaceID:   replaceID,
    Actions:     actions,
  }

  if waitForAction {
    action, err := notification.SendAndWaitForAction(opts)
    if err != nil {
      fmt.Fprintf(os.Stderr, "Error sending notification: %v\n", err)
      os.Exit(1)
    }
    fmt.Println(action)
  } else if printID {
    id, err := notification.SendWithID(opts)
    if err != nil {
      fmt.Fprintf(os.Stderr, "Error sending notification: %v\n", err)
      os.Exit(1)
    }
    fmt.Println(id)
  } else {
    err := notification.Send(opts)
    if err != nil {
      fmt.Fprintf(os.Stderr, "Error sending notification: %v\n", err)
      os.Exit(1)
    }
  }
}
