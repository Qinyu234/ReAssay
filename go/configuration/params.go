package configuration

import (
	"fmt"
	"math"
)

func validateBudgetParams(budget Budget, params Params) error {
	if budget.ContextTokens < 0 {
		return &ValidationError{Field: "budget.contextTokens", Reason: "must not be negative"}
	}
	if budget.MaxSteps < 0 || budget.MaxSteps > 10000 {
		return &ValidationError{Field: "budget.maxSteps", Reason: "must be between 0 and 10000"}
	}
	if budget.Concurrency < 0 || budget.Concurrency > 10000 {
		return &ValidationError{Field: "budget.concurrency", Reason: "must be between 0 and 10000"}
	}
	if math.IsNaN(params.Temperature) || math.IsInf(params.Temperature, 0) ||
		params.Temperature < 0 || params.Temperature > 2 {
		return &ValidationError{Field: "params.temperature", Reason: "must be between 0 and 2"}
	}
	if params.MaxOutput < 0 {
		return &ValidationError{Field: "params.maxOutput", Reason: "must not be negative"}
	}
	switch params.Thinking {
	case "", "low", "medium", "high":
	default:
		return &ValidationError{Field: "params.thinking", Reason: fmt.Sprintf("unknown value %q", params.Thinking)}
	}
	return nil
}
