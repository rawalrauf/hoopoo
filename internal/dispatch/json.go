package dispatch

import (
  "encoding/json"
  "os"
  "sort"
  "strings"
)

type commandRecord struct {
  Route         string   `json:"route"`
  Binary        string   `json:"binary"`
  Group         string   `json:"group"`
  Name          string   `json:"name"`
  Summary       string   `json:"summary"`
  RequiresSudo  bool     `json:"requires_sudo"`
  Hidden        bool     `json:"hidden"`
  Args          string   `json:"args"`
  Examples      []string `json:"examples"`
  Aliases       []string `json:"aliases"`
  FilenameRoute string   `json:"filename_route"`
  Routes        []string `json:"routes"`
}

type commandsOutput struct {
  Ok       bool            `json:"ok"`
  Commands []commandRecord `json:"commands"`
}

type commandOutput struct {
  Ok      bool          `json:"ok"`
  Command commandRecord `json:"command"`
}

func splitPipeTrimmed(raw string) []string {
  values := make([]string, 0)
  for _, part := range strings.Split(raw, "|") {
    value := strings.Trim(part, " ")
    if value != "" {
      values = append(values, value)
    }
  }
  return values
}

func (c *Command) record() commandRecord {
  examples := splitPipeTrimmed(c.Examples)
  aliases := splitPipeTrimmed(strings.Join(c.AliasRoutes, "|"))

  routeSet := map[string]struct{}{
    c.Route:         {},
    c.FallbackRoute: {},
  }
  for _, alias := range aliases {
    routeSet[alias] = struct{}{}
  }
  routes := make([]string, 0, len(routeSet))
  for route := range routeSet {
    routes = append(routes, route)
  }
  sort.Strings(routes)

  return commandRecord{
    Route:         c.Route,
    Binary:        c.Key,
    Group:         c.Group,
    Name:          c.Name,
    Summary:       c.Summary,
    RequiresSudo:  c.RequiresSudo,
    Hidden:        c.Hidden,
    Args:          c.Args,
    Examples:      examples,
    Aliases:       aliases,
    FilenameRoute: c.FallbackRoute,
    Routes:        routes,
  }
}

func encodeJSON(value any) {
  encoder := json.NewEncoder(os.Stdout)
  encoder.SetEscapeHTML(false)
  encoder.SetIndent("", "  ")
  encoder.Encode(value)
}

func (r *Registry) showCommandsJSON(includeAll bool) {
  keys := r.sortedKeys(includeAll)
  records := make([]commandRecord, 0, len(keys))
  for _, c := range keys {
    records = append(records, c.record())
  }
  encodeJSON(commandsOutput{Ok: true, Commands: records})
}

func (r *Registry) showCommandJSON(c *Command) {
  encodeJSON(commandOutput{Ok: true, Command: c.record()})
}
