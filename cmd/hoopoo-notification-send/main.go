// hoopoo:summary=Send a desktop notification
// hoopoo:args=<headline> [description] [options]
// hoopoo:examples=hoopoo notification send -g "󰔛" "Reminder" "5 minutes are up" -u critical

package main

import (
  "fmt"
  "os"

  "hoopoo/pkg/notification"
)

func main() {
  if len(os.Args) < 2 {
    fmt.Fprintln(os.Stderr, "Usage: hoopoo notification send [options] <headline> [description]")
    fmt.Fprintln(os.Stderr, "Options:")
    fmt.Fprintln(os.Stderr, "  -g <glyph>         Icon glyph to show before headline")
    fmt.Fprintln(os.Stderr, "  -u <urgency>       Urgency level (low, normal, critical)")
    fmt.Fprintln(os.Stderr, "  -i <icon>          Icon name or path")
    fmt.Fprintln(os.Stderr, "  -t <timeout>       Timeout in milliseconds")
    fmt.Fprintln(os.Stderr, "  -s <sound>         Play sound file with notification")
    fmt.Fprintln(os.Stderr, "  -A <action>        Action button (e.g. 'default=Open')")
    fmt.Fprintln(os.Stderr, "  -w                 Wait for action response")
    os.Exit(1)
  }

  var positional []string
  glyph := ""
  urgency := ""
  icon := ""
  timeout := 0
  soundFile := ""
  waitForAction := false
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
    
    if arg == "-w" {
      waitForAction = true
      i++
      continue
    }
    
    if arg == "-A" && i+1 < len(os.Args) {
      actions = append(actions, os.Args[i+1])
      waitForAction = true  // Auto-enable wait when actions are present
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

  if len(positional) < 1 {
    fmt.Fprintln(os.Stderr, "Error: headline is required")
    os.Exit(1)
  }

  headline := positional[0]
  description := ""
  
  if len(positional) >= 2 {
    description = positional[1]
  }

  opts := notification.Options{
    Glyph:       glyph,
    Headline:    headline,
    Description: description,
    Urgency:     urgency,
    Icon:        icon,
    Timeout:     timeout,
    SoundFile:   soundFile,
    Actions:     actions,
  }

  if waitForAction {
    action, err := notification.SendAndWaitForAction(opts)
    if err != nil {
      fmt.Fprintf(os.Stderr, "Error sending notification: %v\n", err)
      os.Exit(1)
    }
    fmt.Println(action)
  } else {
    err := notification.Send(opts)
    if err != nil {
      fmt.Fprintf(os.Stderr, "Error sending notification: %v\n", err)
      os.Exit(1)
    }
  }
}
