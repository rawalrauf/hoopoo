package dispatch

import (
  "fmt"
  "os"
  "strings"
)

func Run(args []string) int {
  r := defaultRegistry

  if len(args) == 0 {
    r.showMainHelp()
    return 0
  }

  switch args[0] {
  case "--help", "-h":
    r.showMainHelp()
    return 0
  case "commands":
    return r.parseCommandsArgs(args)
  case "qt":
    return runQt(args[1:])
  default:
    return r.dispatchFastOrHelp(args)
  }
}

func containsJSONFlag(args []string) bool {
  joined := " " + strings.Join(args, " ") + " "
  return strings.Contains(joined, " --json ")
}

func (r *Registry) dispatchFastOrHelp(args []string) int {
  if c, count := r.resolveDirect(args); c != nil {
    remaining := args[count:]

    if len(remaining) > 0 && (remaining[0] == "--help" || remaining[0] == "-h") {
      if containsJSONFlag(remaining) {
        r.showCommandJSON(c)
      } else {
        r.showCommandHelp(c)
      }
      return 0
    }

    if len(remaining) == 0 && c.requiresArgs() {
      if count == 1 && r.groupHasChildCommands(args[0]) {
        r.showGroupHelp(args[0], false)
      } else {
        r.showCommandHelp(c)
      }
      return 0
    }

    c.Run(remaining)
    return 0
  }

  if len(args) == 1 && r.groupHasBinaryCommands(args[0]) {
    r.showGroupHelp(args[0], false)
    return 0
  }

  if len(args) >= 2 && (args[1] == "--help" || args[1] == "-h") && r.groupHasBinaryCommands(args[0]) {
    r.showGroupHelp(args[0], false)
    return 0
  }

  return r.dispatchOrHelp(args)
}

func (r *Registry) dispatchOrHelp(args []string) int {
  if c, count := r.resolveRoute(args); c != nil {
    remaining := args[count:]

    if len(remaining) > 0 && (remaining[0] == "--help" || remaining[0] == "-h") {
      if containsJSONFlag(remaining) {
        r.showCommandJSON(c)
      } else {
        r.showCommandHelp(c)
      }
      return 0
    }

    if len(remaining) == 0 && c.requiresArgs() {
      if count == 1 && r.groupExists(args[0]) {
        r.showGroupHelp(args[0], false)
      } else {
        r.showCommandHelp(c)
      }
      return 0
    }

    c.Run(remaining)
    return 0
  }

  if len(args) == 1 && r.groupExists(args[0]) {
    r.showGroupHelp(args[0], false)
    return 0
  }

  if len(args) >= 2 && (args[1] == "--help" || args[1] == "-h") && r.groupExists(args[0]) {
    r.showGroupHelp(args[0], false)
    return 0
  }

  if r.showPrefixHelp("hoopoo " + strings.Join(args, " ")) {
    return 0
  }

  fmt.Fprintf(os.Stderr, "Unknown Hoopoo command: hoopoo %s\n", strings.Join(args, " "))
  if suggestion := r.suggestCommand(args[0]); suggestion != "" {
    fmt.Fprintf(os.Stderr, "Did you mean: hoopoo %s ?\n", suggestion)
  }
  fmt.Fprintln(os.Stderr, "Run 'hoopoo commands --all' to discover available commands.")
  return 127
}
