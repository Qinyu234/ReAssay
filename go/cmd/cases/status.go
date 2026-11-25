package main

import (
	"errors"

	"reassay/cases"
)

func classifyRun(status string, err error) (string, string) {
	switch {
	case errors.Is(err, cases.ErrSkipped):
		return "skipped", err.Error()
	case err != nil:
		return "failed", err.Error()
	default:
		return status, ""
	}
}
