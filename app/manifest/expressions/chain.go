package expressions

import (
	"errors"
	"fmt"
	"strings"
)

// Parse splits a single expression, after fallback alternatives have been separated.
func Parse(expr string) (string, []string, error) {
	if !strings.HasPrefix(expr, "{{") || !strings.HasSuffix(expr, "}}") {
		return "", nil, errors.New("expected a complete expression")
	}
	parts := strings.Split(expr[2:len(expr)-2], "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
		if i == 0 {
			if parts[i] == "" || strings.ContainsAny(parts[i], "{}?") {
				return "", nil, errors.New("invalid expression source")
			}
			continue
		}
		switch parts[i] {
		case "trim", "uppercase", "lowercase", "length", "string", "integer", "decimal", "boolean", "base64", "base64url", "urlquery":
		default:
			return "", nil, fmt.Errorf("invalid expression function at position %d", i)
		}
	}
	return "{{" + parts[0] + "}}", parts[1:], nil
}

// Validate checks only pipeline expressions, leaving legacy literals unchanged.
func Validate(value string) error {
	if !strings.Contains(value, "|") {
		return nil
	}
	for part := range strings.SplitSeq(strings.ReplaceAll(value, "???", "??"), "??") {
		if strings.HasPrefix(part, "{{") && strings.Contains(part, "|") {
			if _, _, err := Parse(part); err != nil {
				return err
			}
		}
	}
	return nil
}
