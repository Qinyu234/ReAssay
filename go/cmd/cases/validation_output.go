package main

import (
	"fmt"
	"io"

	"reassay/cases"
)

func listPlans(plans []cases.Plan, stdout io.Writer) int {
	for _, plan := range plans {
		fmt.Fprintf(stdout, "%-24s %-7s %s\n", plan.ID, plan.Lang, plan.Title)
	}
	return 0
}

func reportValidation(plans []cases.Plan, asJSON, explicit bool, stdout io.Writer) int {
	results := make([]outcome, 0, len(plans))
	for _, plan := range plans {
		results = append(results, validatedOutcome(plan))
	}
	if asJSON {
		return encodeResults(results, stdout)
	}
	for _, result := range results {
		fmt.Fprintf(stdout, "valid   %-24s %-7s %s\n", result.ID, result.Lang, result.Title)
	}
	fmt.Fprintf(stdout, "\n%d fixtures validated\n", len(results))
	if !explicit {
		fmt.Fprintf(stdout, "Set %s=1 to run toolchain integration tests.\n", cases.RunEnv)
	}
	return 0
}
