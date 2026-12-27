package dispatch

import (
  "fmt"
  "regexp"
  "sort"
  "strings"

  "hoopoo/internal/metadata"
)

type Command struct {
  metadata.Spec
  Run func(argv []string)
}

type Registry struct {
  commands          []*Command
  byKey             map[string]*Command
  byBinary          map[string]*Command
  routeToKey        map[string]*Command
  routeIsAlias      map[string]bool
  collisions        []string
  groupDescriptions map[string]string
}

func NewRegistry() *Registry {
  r := &Registry{
    byKey:             map[string]*Command{},
    byBinary:          map[string]*Command{},
    routeToKey:        map[string]*Command{},
    routeIsAlias:      map[string]bool{},
    groupDescriptions: groupDescriptions(),
  }
  list := generatedCommands()
  for i := range list {
    c := &list[i]
    r.register(c)
  }
  return r
}

var defaultRegistry = NewRegistry()

func RunByBinary(binary string, argv []string) bool {
  c, ok := defaultRegistry.byBinary[binary]
  if !ok {
    return false
  }
  c.Run(argv)
  return true
}

func (r *Registry) register(c *Command) {
  r.commands = append(r.commands, c)
  r.byKey[c.Key] = c
  r.byBinary[c.Key] = c
  r.registerRoute(c.Route, c, false)
  r.registerRoute(c.FallbackRoute, c, false)
  for _, alias := range c.AliasRoutes {
    r.registerRoute(alias, c, true)
  }
}

func (r *Registry) registerRoute(route string, c *Command, isAlias bool) {
  if route == "" || c.Key == "" {
    return
  }
  if existing, ok := r.routeToKey[route]; ok && existing.Key != c.Key {
    r.collisions = append(r.collisions, fmt.Sprintf("%s -> %s conflicts with %s", route, existing.Key, c.Key))
    return
  }
  r.routeToKey[route] = c
  if isAlias {
    r.routeIsAlias[route] = true
  }
}

var optionalArgsRe = regexp.MustCompile(`\[[^][]*\]`)

func (c *Command) requiresArgs() bool {
  required := optionalArgsRe.ReplaceAllString(c.Args, "")
  required = strings.ReplaceAll(required, " ", "")
  return required != ""
}

func fallbackGroupFor(c *Command) string {
  fallback := strings.TrimPrefix(c.FallbackRoute, "hoopoo ")
  if idx := strings.IndexByte(fallback, ' '); idx >= 0 {
    return fallback[:idx]
  }
  return fallback
}

func routeForGroup(c *Command, group string) string {
  if fallbackGroupFor(c) == group && c.Group != group {
    return c.FallbackRoute
  }
  return c.Route
}

func usageForGroup(c *Command, group string) string {
  route := routeForGroup(c, group)
  if c.Args != "" {
    route += " " + c.Args
  }
  return route
}

type routeRow struct {
  route   string
  key     string
  command *Command
}

func sortRouteRows(rows []routeRow) []*Command {
  sort.SliceStable(rows, func(i, j int) bool {
    if rows[i].route != rows[j].route {
      return rows[i].route < rows[j].route
    }
    return rows[i].key < rows[j].key
  })
  out := make([]*Command, len(rows))
  for i := range rows {
    out[i] = rows[i].command
  }
  return out
}

func (r *Registry) sortedKeys(includeAll bool) []*Command {
  rows := make([]routeRow, 0, len(r.commands))
  for _, c := range r.commands {
    if !includeAll && c.Hidden {
      continue
    }
    rows = append(rows, routeRow{route: c.Route, key: c.Key, command: c})
  }
  return sortRouteRows(rows)
}

func (r *Registry) sortedGroupKeys(group string, includeAll bool) []*Command {
  rows := make([]routeRow, 0, len(r.commands))
  for _, c := range r.commands {
    if !includeAll && c.Hidden {
      continue
    }
    if c.Group != group && fallbackGroupFor(c) != group {
      continue
    }
    rows = append(rows, routeRow{route: routeForGroup(c, group), key: c.Key, command: c})
  }
  return sortRouteRows(rows)
}

func (r *Registry) groupExists(group string) bool {
  for _, c := range r.commands {
    if c.Group == group && c.Name != "" {
      return true
    }
  }
  return false
}

func (r *Registry) groupHasChildCommands(group string) bool {
  prefix := "hoopoo-" + group + "-"
  for _, c := range r.commands {
    if strings.HasPrefix(c.Key, prefix) {
      return true
    }
  }
  return false
}

func (r *Registry) groupHasBinaryCommands(group string) bool {
  if _, ok := r.byBinary["hoopoo-"+group]; ok {
    return true
  }
  return r.groupHasChildCommands(group)
}

func (r *Registry) resolveDirect(args []string) (*Command, int) {
  for prefixCount := len(args); prefixCount >= 1; prefixCount-- {
    binary := "hoopoo-" + strings.Join(args[:prefixCount], "-")
    if c, ok := r.byBinary[binary]; ok {
      return c, prefixCount
    }
  }
  return nil, 0
}

func (r *Registry) resolveRoute(args []string) (*Command, int) {
  for prefixCount := len(args); prefixCount >= 1; prefixCount-- {
    route := "hoopoo " + strings.Join(args[:prefixCount], " ")
    if c, ok := r.routeToKey[route]; ok {
      return c, prefixCount
    }
  }
  return nil, 0
}

func (r *Registry) suggestCommand(first string) string {
  for route := range r.routeToKey {
    candidate := strings.TrimPrefix(route, "hoopoo ")
    if strings.HasPrefix(candidate, first) {
      if idx := strings.IndexByte(candidate, ' '); idx >= 0 {
        return candidate[:idx]
      }
      return candidate
    }
  }
  return ""
}
