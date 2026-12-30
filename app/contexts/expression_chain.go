package contexts

import (
	"encoding/base64"
	"net/url"
	"strings"
	"unicode/utf8"
)

// A missing input or invalid conversion can be handled by the existing fallback operators.
func applyFunctions(value any, steps []string) any {
	for _, step := range steps {
		if value == nil {
			return nil
		}
		switch step {
		case "string", "integer", "decimal", "boolean":
			converted, err := convertScalar(value, step)
			if err != nil {
				return nil
			}
			value = converted
		case "length":
			switch v := value.(type) {
			case string:
				value = utf8.RuneCountInString(v)
			case []any:
				value = len(v)
			case map[string]any:
				value = len(v)
			default:
				return nil
			}
		default:
			text, ok := value.(string)
			if !ok {
				return nil
			}
			switch step {
			case "trim":
				value = strings.TrimSpace(text)
			case "uppercase":
				value = strings.ToUpper(text)
			case "lowercase":
				value = strings.ToLower(text)
			case "base64":
				value = base64.StdEncoding.EncodeToString([]byte(text))
			case "base64url":
				value = base64.RawURLEncoding.EncodeToString([]byte(text))
			case "urlquery":
				value = url.QueryEscape(text)
			default:
				return nil
			}
		}
	}
	return value
}
