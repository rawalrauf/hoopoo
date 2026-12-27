package dispatch

import (
  "fmt"
  "io"
  "os"
  "sort"
  "strings"
  "unicode"
  "unicode/utf8"
)

func groupDescriptions() map[string]string {
  return map[string]string{
    "ac":             "AC power detection",
    "battery":        "Battery status helpers",
    "branch":         "Hoopoo git branch management",
    "branding":       "About and system branding",
    "brightness":     "Display and keyboard brightness",
    "capture":        "Screenshots and screen recording",
    "channel":        "Hoopoo release channel management",
    "cmd":            "Command and shortcut helpers",
    "config":         "System configuration helpers",
    "debug":          "Diagnostics and support logs",
    "default":        "Default application selection",
    "dev":            "Hoopoo development tools",
    "drive":          "Drive selection and encryption",
    "font":           "Font management",
    "hibernation":    "Hibernation setup and removal",
    "hook":           "User hook runner",
    "hw":             "Hardware detection and controls",
    "niri":           "Niri window, monitor, and toggle controls",
    "install":        "Optional software installers",
    "launch":         "Application launchers",
    "menu":           "Hoopoo menu commands",
    "migrate":        "Migration runner",
    "notification":   "Notification helpers",
    "npx":            "NPX package wrappers",
    "pkg":            "Package management helpers",
    "plymouth":       "Plymouth boot theme management",
    "powerprofiles":  "Power profile management",
    "refresh":        "Reset config to defaults",
    "reinstall":      "Reinstall and reset workflows",
    "reminder":       "Desktop notification reminders",
    "remove":         "Removal workflows",
    "restart":        "Restart Hoopoo components",
    "setup":          "Interactive setup wizards",
    "snapshot":       "System snapshots",
    "sudo":           "Sudo configuration helpers",
    "swayosd":        "SwayOSD status display helpers",
    "system":         "Reboot, shutdown, logout, and lock",
    "theme":          "Theme management",
    "toggle":         "Toggle Hoopoo features",
    "transcode":      "Image and video transcoding",
    "tui":            "Terminal UI launchers",
    "tz":             "Timezone selection",
    "update":         "Hoopoo and system updates",
    "version":        "Version and channel information",
    "voxtype":        "Voxtype dictation",
    "weather":        "Weather status",
    "webapp":         "Web app launchers",
    "wifi":           "Wi-Fi helpers",
    "windows":        "Windows VM management",
  }
}

type tableRow struct {
  command string
  rest    string
}

func printCommandTable(w io.Writer, rows []tableRow) {
  for _, row := range rows {
    if row.command == "" {
      continue
    }
    fmt.Fprintf(w, "  %s:\n", row.command)
    fmt.Fprintf(w, "    %s\n\n", row.rest)
  }
}

func printAliasTable(w io.Writer, rows []tableRow) {
  maxWidth := 0
  for _, row := range rows {
    if row.command == "" {
      continue
    }
    width := utf8.RuneCountInString(row.command)
    if width > maxWidth {
      maxWidth = width
    }
  }
  for _, row := range rows {
    if row.command == "" {
      continue
    }
    fmt.Fprintf(w, "  %-*s  %s\n", maxWidth, row.command, row.rest)
  }
}

func (r *Registry) showMainHelp() {
  fmt.Print(`Hoopoo command center

Usage:
  hoopoo <command> [args...]
  hoopoo commands [--all] [--json] [--check]
  hoopoo <group> --help
  hoopoo <group> <command> --help

Common commands:
  hoopoo update              Update Hoopoo and system packages
  hoopoo theme list          List available themes
  hoopoo theme set <name>    Apply a theme
  hoopoo font list           List available fonts
  hoopoo screenshot          Take a screenshot
  hoopoo debug               Print debugging information

Groups:
`)
  r.showGroupList()
  fmt.Print(`
Discovery:
  hoopoo commands            List all commands
  hoopoo commands --all      Include commands explicitly marked hidden
  hoopoo commands --json     Machine-readable command list
  hoopoo commands --check    Validate command metadata and routes
`)
}

func (r *Registry) showGroupList() {
  groups := make([]string, 0, len(r.groupDescriptions))
  for group := range r.groupDescriptions {
    groups = append(groups, group)
  }
  sort.Strings(groups)
  for _, group := range groups {
    if group == "" {
      continue
    }
    fmt.Printf("  %-14s %s\n", group, r.groupDescriptions[group])
  }
}

func showCommandsHelp(w io.Writer) {
  fmt.Fprint(w, `Usage:
  hoopoo commands [--all] [--json] [--markdown] [--check]

List commands known to the Hoopoo command center.

Options:
  --all       Include commands explicitly marked hidden
  --json      Emit machine-readable JSON
  --markdown  Emit a Markdown command table
  --check     Validate command metadata and route collisions
`)
}

func (r *Registry) showCommands(includeAll bool) {
  if includeAll {
    fmt.Println("Hoopoo commands (all):")
  } else {
    fmt.Println("Hoopoo commands:")
  }

  keys := r.sortedKeys(includeAll)
  rows := make([]tableRow, 0, len(keys))
  for _, c := range keys {
    rows = append(rows, tableRow{command: c.Usage, rest: c.Summary})
  }
  printCommandTable(os.Stdout, rows)

  type aliasRow struct {
    alias string
    route string
  }
  aliasRows := make([]aliasRow, 0)
  for aliasRoute := range r.routeIsAlias {
    c := r.routeToKey[aliasRoute]
    if c == nil {
      continue
    }
    if !includeAll && c.Hidden {
      continue
    }
    aliasRows = append(aliasRows, aliasRow{alias: aliasRoute, route: c.Route})
  }
  if len(aliasRows) > 0 {
    sort.Slice(aliasRows, func(i, j int) bool {
      li := aliasRows[i].alias + "\t" + aliasRows[i].route
      lj := aliasRows[j].alias + "\t" + aliasRows[j].route
      return li < lj
    })
    table := make([]tableRow, 0, len(aliasRows))
    for _, a := range aliasRows {
      table = append(table, tableRow{command: a.alias, rest: a.route})
    }
    fmt.Println("")
    fmt.Println("Aliases:")
    printAliasTable(os.Stdout, table)
  }
}

func markdownEscape(value string) string {
  return strings.ReplaceAll(value, "|", `\|`)
}

func (r *Registry) showCommandsMarkdown(includeAll bool) {
  fmt.Println("| Command | Binary | Summary |")
  fmt.Println("| --- | --- | --- |")
  for _, c := range r.sortedKeys(includeAll) {
    fmt.Printf("| `%s` | `%s` | %s |\n", markdownEscape(c.Usage), markdownEscape(c.Key), markdownEscape(c.Summary))
  }
}

func (r *Registry) showCommandsCheck() int {
  failures := 0
  for _, collision := range r.collisions {
    fmt.Fprintf(os.Stderr, "Route collision: %s\n", collision)
    failures++
  }
  for _, c := range r.commands {
    if !c.HasSummary {
      fmt.Fprintf(os.Stderr, "Missing metadata summary: %s\n", c.Key)
      failures++
    }
    for _, metadataError := range c.MetadataErrors {
      if metadataError == "" {
        continue
      }
      fmt.Fprintf(os.Stderr, "Invalid metadata in %s: %s\n", c.Key, metadataError)
      failures++
    }
  }
  if failures > 0 {
    fmt.Fprintf(os.Stderr, "Command metadata check failed (%d issues)\n", failures)
    return 1
  }
  fmt.Printf("Command metadata check passed (%d commands)\n", len(r.commands))
  return 0
}

func pipeValuesAsLines(values string) []string {
  lines := make([]string, 0)
  for _, part := range strings.Split(values, "|") {
    value := strings.TrimPrefix(part, " ")
    value = strings.TrimSuffix(value, " ")
    if value != "" {
      lines = append(lines, value)
    }
  }
  return lines
}

func capitalizeFirst(value string) string {
  r, size := utf8.DecodeRuneInString(value)
  if r == utf8.RuneError {
    return value
  }
  return string(unicode.ToUpper(r)) + value[size:]
}

func (r *Registry) showGroupHelp(group string, includeAll bool) {
  title := r.groupDescriptions[group]
  if title != "" {
    fmt.Printf("%s commands — %s:\n", capitalizeFirst(group), title)
  } else {
    fmt.Printf("%s commands:\n", capitalizeFirst(group))
  }

  keys := r.sortedGroupKeys(group, includeAll)
  rows := make([]tableRow, 0, len(keys))
  for _, c := range keys {
    rows = append(rows, tableRow{command: usageForGroup(c, group), rest: c.Summary})
  }
  if len(rows) > 0 {
    printCommandTable(os.Stdout, rows)
  } else {
    fmt.Println("  No documented commands found. Try: hoopoo commands --all")
  }
}

func (r *Registry) showPrefixHelp(prefix string) bool {
  prefixWithSpace := prefix + " "
  rows := make([]tableRow, 0)
  for _, c := range r.sortedKeys(false) {
    if strings.HasPrefix(c.Usage, prefixWithSpace) {
      rows = append(rows, tableRow{command: c.Usage, rest: c.Summary})
    }
  }
  if len(rows) == 0 {
    return false
  }
  fmt.Printf("%s commands:\n", strings.TrimPrefix(prefix, "hoopoo "))
  printCommandTable(os.Stdout, rows)
  return true
}

func (r *Registry) showRelatedCommands(c *Command) {
  if c.Name != "" {
    return
  }
  group := c.Group
  rows := make([]tableRow, 0)
  for _, child := range r.sortedGroupKeys(group, false) {
    if child.Key == c.Key {
      continue
    }
    rows = append(rows, tableRow{command: usageForGroup(child, group), rest: child.Summary})
  }
  if len(rows) > 0 {
    fmt.Println("")
    fmt.Println("Related commands:")
    printCommandTable(os.Stdout, rows)
  }
}

func (r *Registry) showCommandHelp(c *Command) {
  fmt.Println("Usage:")
  fmt.Printf("  %s\n", c.Usage)
  fmt.Println("")
  fmt.Println(c.Summary)

  if c.Args != "" {
    fmt.Println("")
    fmt.Println("Arguments:")
    fmt.Printf("  %s\n", c.Args)
  }

  if c.Examples != "" {
    fmt.Println("")
    fmt.Println("Examples:")
    for _, example := range pipeValuesAsLines(c.Examples) {
      fmt.Printf("  %s\n", example)
    }
  }

  aliases := strings.Join(c.AliasRoutes, "|")
  if aliases != "" {
    fmt.Println("")
    fmt.Println("Aliases:")
    for _, alias := range pipeValuesAsLines(aliases) {
      fmt.Printf("  %s\n", alias)
    }
  }

  fmt.Println("")
  fmt.Println("Binary:")
  fmt.Printf("  %s\n", c.Key)

  if c.FallbackRoute != c.Route {
    fmt.Println("")
    fmt.Println("Filename route:")
    fmt.Printf("  %s\n", c.FallbackRoute)
  }

  r.showRelatedCommands(c)
}

func (r *Registry) parseCommandsArgs(args []string) int {
  includeAll := false
  jsonOutput := false
  markdown := false
  check := false

  for _, arg := range args[1:] {
    switch arg {
    case "--all":
      includeAll = true
    case "--json":
      jsonOutput = true
    case "--markdown":
      markdown = true
    case "--check":
      check = true
    case "--help", "-h":
      showCommandsHelp(os.Stdout)
      return 0
    default:
      fmt.Fprintf(os.Stderr, "Unknown option for hoopoo commands: %s\n", arg)
      showCommandsHelp(os.Stderr)
      return 2
    }
  }

  switch {
  case check:
    return r.showCommandsCheck()
  case jsonOutput:
    r.showCommandsJSON(includeAll)
    return 0
  case markdown:
    r.showCommandsMarkdown(includeAll)
    return 0
  default:
    r.showCommands(includeAll)
    return 0
  }
}
