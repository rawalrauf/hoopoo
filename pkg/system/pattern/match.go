package pattern

import (
	"regexp"
	"strings"
)

// Match checks if a string matches a pattern
// Supports three pattern types:
// 1. Regex: prefix with 'r' - e.g., "r^org\.hoopoo\.[^.]+$"
// 2. Wildcard: use '*' - e.g., "hoopoo-qt.*", "*-Default"
// 3. Exact: plain string - e.g., "org.hoopoo.wifi"
func Match(input, pattern string) bool {
	// Regex pattern (starts with 'r')
	if strings.HasPrefix(pattern, "r") {
		regexPattern := strings.TrimPrefix(pattern, "r")
		re, err := regexp.Compile(regexPattern)
		if err != nil {
			// Invalid regex - treat as no match
			return false
		}
		return re.MatchString(input)
	}

	// Exact match (no wildcard)
	if !strings.Contains(pattern, "*") {
		return input == pattern
	}

	// Wildcard patterns
	if strings.HasSuffix(pattern, "*") {
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(input, prefix)
	}

	if strings.HasPrefix(pattern, "*") {
		suffix := strings.TrimPrefix(pattern, "*")
		return strings.HasSuffix(input, suffix)
	}

	// Middle wildcard: "prefix*suffix"
	if idx := strings.Index(pattern, "*"); idx > 0 {
		prefix := pattern[:idx]
		suffix := pattern[idx+1:]
		return strings.HasPrefix(input, prefix) && strings.HasSuffix(input, suffix)
	}

	return false
}

// Rule represents a matching rule (like niri's window-rule)
type Rule struct {
	AppID string // Pattern for app-id matching (empty = skip)
	Title string // Pattern for title matching (empty = skip)
}

// MatchRule checks if app-id and/or title match the rule
// Both conditions must match if specified (AND logic)
func MatchRule(appID, title string, rule Rule) bool {
	// If both are empty, it's an invalid rule
	if rule.AppID == "" && rule.Title == "" {
		return false
	}

	// Check app-id if specified
	if rule.AppID != "" {
		if !Match(appID, rule.AppID) {
			return false
		}
	}

	// Check title if specified
	if rule.Title != "" {
		if !Match(title, rule.Title) {
			return false
		}
	}

	// All specified conditions matched
	return true
}

// MatchAny checks if app-id/title matches any rule in a list
func MatchAny(appID, title string, rules []Rule) bool {
	for _, rule := range rules {
		if MatchRule(appID, title, rule) {
			return true
		}
	}
	return false
}
