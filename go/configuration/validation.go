package configuration

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func validateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return &ValidationError{Field: "name", Reason: "must not be empty"}
	}
	if utf8.RuneCountInString(name) > 80 {
		return &ValidationError{Field: "name", Reason: "must be at most 80 characters"}
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return &ValidationError{Field: "name", Reason: "must not contain control characters"}
		}
	}
	return nil
}

func validateOptionalText(field, value string) error {
	if utf8.RuneCountInString(value) > 200 {
		return &ValidationError{Field: field, Reason: "must be at most 200 characters"}
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return &ValidationError{Field: field, Reason: "must not contain control characters"}
		}
	}
	return nil
}

func normalizeRevision(content *Revision) {
	instructions := make([]string, len(content.Instructions))
	copy(instructions, content.Instructions)
	components := make([]Component, len(content.Components))
	copy(components, content.Components)
	content.Instructions = instructions
	content.Components = components
}
