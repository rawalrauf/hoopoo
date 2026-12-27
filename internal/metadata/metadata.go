package metadata

import (
  "bufio"
  "os"
  "path/filepath"
  "regexp"
  "strings"
)

const scanLimit = 80

var (
  metaRe     = regexp.MustCompile(`^[[:space:]]*(#|//)[[:space:]]*hoopoo:([[:alnum:]_-]+)=(.*)$`)
  commentRe  = regexp.MustCompile(`^[[:space:]]*(#|//)[[:space:]]*(.+)$`)
  blankRe    = regexp.MustCompile(`^[[:space:]]*$`)
  commentPt  = regexp.MustCompile(`^[[:space:]]*(#|//)`)
)

type Spec struct {
  Key             string
  Package         string
  Group           string
  Name            string
  Summary         string
  Args            string
  Examples        string
  Aliases         string
  RequiresSudo    bool
  Hidden          bool
  HasSummary      bool
  MetadataErrors  []string
  Route           string
  FallbackRoute   string
  Usage           string
  AliasRoutes     []string
}

func ParseFile(path string) (Spec, error) {
  key := filepath.Base(filepath.Dir(path))
  stem := strings.TrimPrefix(key, "hoopoo-")
  spec := Spec{
    Key:     key,
    Package: "cmd_" + strings.ReplaceAll(stem, "-", "_"),
  }

  f, err := os.Open(path)
  if err != nil {
    return spec, err
  }
  defer f.Close()

  var group, name, summary, args, examples, aliases, requiresSudo, hidden, fallbackSummary string
  nameSeen := false

  scanner := bufio.NewScanner(f)
  scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
  lineCount := 0
  for scanner.Scan() && lineCount < scanLimit {
    line := scanner.Text()
    lineCount++

    if lineCount == 1 && strings.HasPrefix(line, "#!") {
      continue
    }
    if blankRe.MatchString(line) {
      continue
    }
    if !commentPt.MatchString(line) {
      break
    }

    if m := metaRe.FindStringSubmatch(line); m != nil {
      metaKey := m[2]
      value := normalizeValue(m[3])
      switch metaKey {
      case "group":
        group = value
      case "name":
        name = value
        nameSeen = true
      case "summary":
        summary = value
        if value != "" {
          spec.HasSummary = true
        }
      case "args":
        args = value
      case "examples":
        examples = value
      case "alias", "aliases":
        aliases = value
      case "requires-sudo":
        requiresSudo = value
        if value != "true" {
          spec.MetadataErrors = append(spec.MetadataErrors, "requires-sudo must be omitted or true")
        }
      case "hidden":
        hidden = value
        if value != "true" {
          spec.MetadataErrors = append(spec.MetadataErrors, "hidden must be omitted or true")
        }
      }
    } else if fallbackSummary == "" {
      if m := commentRe.FindStringSubmatch(line); m != nil {
        value := normalizeValue(m[2])
        if value == "" || strings.HasPrefix(value, "hoopoo:") {
          value = ""
        }
        fallbackSummary = value
      }
    }
  }
  if err := scanner.Err(); err != nil {
    return spec, err
  }

  fallbackGroup := stem
  fallbackName := ""
  fallbackRoute := "hoopoo " + strings.ReplaceAll(stem, "-", " ")
  if idx := strings.Index(stem, "-"); idx >= 0 {
    fallbackGroup = stem[:idx]
    fallbackName = strings.ReplaceAll(stem[idx+1:], "-", " ")
  }

  if group == "" {
    group = fallbackGroup
  }
  if !nameSeen {
    name = fallbackName
  }
  if summary == "" && fallbackSummary != "" {
    summary = fallbackSummary
  }
  if summary == "" {
    summary = "Run the " + strings.ReplaceAll(stem, "-", " ") + " command"
  }
  route := "hoopoo " + group
  if name != "" {
    route += " " + name
  }
  usage := route
  if args != "" {
    usage += " " + args
  }

  spec.Group = group
  spec.Name = name
  spec.Summary = summary
  spec.Args = args
  spec.Examples = examples
  spec.Aliases = aliases
  spec.RequiresSudo = requiresSudo == "true"
  spec.Hidden = hidden == "true"
  spec.Route = route
  spec.FallbackRoute = fallbackRoute
  spec.Usage = usage

  for _, part := range strings.Split(aliases, "|") {
    aliasRoute := strings.TrimPrefix(part, " ")
    aliasRoute = strings.TrimSuffix(aliasRoute, " ")
    if aliasRoute == "" || aliasRoute == route {
      continue
    }
    spec.AliasRoutes = append(spec.AliasRoutes, aliasRoute)
  }

  return spec, nil
}

func normalizeValue(v string) string {
  v = strings.TrimSuffix(v, "\r")
  return strings.ReplaceAll(v, "\t", " ")
}
