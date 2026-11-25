package configuration

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func validateRevision(content *Revision) error {
	if err := validateOptionalText("provider", content.Provider); err != nil {
		return err
	}
	if err := validateOptionalText("model", content.Model); err != nil {
		return err
	}
	if err := validateOptionalText("persona", content.Persona); err != nil {
		return err
	}
	if len(content.Instructions) > 100 {
		return &ValidationError{Field: "instructions", Reason: "must contain at most 100 entries"}
	}
	for i, instruction := range content.Instructions {
		field := fmt.Sprintf("instructions[%d]", i)
		if strings.TrimSpace(instruction) == "" {
			return &ValidationError{Field: field, Reason: "must not be empty"}
		}
		if utf8.RuneCountInString(instruction) > 200 {
			return &ValidationError{Field: field, Reason: "must be at most 200 characters"}
		}
	}
	if err := validateComponents(content.Components); err != nil {
		return err
	}
	return validateBudgetParams(content.Budget, content.Params)
}
