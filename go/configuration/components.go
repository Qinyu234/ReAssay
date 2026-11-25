package configuration

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func validateComponents(components []Component) error {
	for i, component := range components {
		field := fmt.Sprintf("components[%d]", i)
		switch component.Kind {
		case "mcp", "skill", "tool", "persona":
		default:
			return &ValidationError{Field: field + ".kind", Reason: fmt.Sprintf("unknown kind %q", component.Kind)}
		}
		if strings.TrimSpace(component.ID) == "" {
			return &ValidationError{Field: field + ".id", Reason: "must not be empty"}
		}
		if utf8.RuneCountInString(component.ID) > 200 {
			return &ValidationError{Field: field + ".id", Reason: "must be at most 200 characters"}
		}
	}
	return nil
}
