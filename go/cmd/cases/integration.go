package main

import (
	"context"
	"io"
	"path/filepath"
	"time"

	"reassay/cases"
)

func runPlans(root string, plans []cases.Plan, asJSON bool, stdout io.Writer) int {
	results := make([]outcome, 0, len(plans))
	failed := 0
	skipped := 0
	for _, plan := range plans {
		started := time.Now()
		output := stdout
		if asJSON {
			output = io.Discard
		}
		report, runErr := cases.Run(context.Background(), filepath.Join(root, plan.ID), output)
		item := outcome{
			ID: plan.ID, Lang: plan.Lang, Title: plan.Title,
			Status: report.Status, Variant: report.Variant, Commands: report.Commands,
			Elapsed: elapsedSince(started),
		}
		item.Status, item.Error = classifyRun(report.Status, runErr)
		if item.Status == "failed" {
			failed++
		}
		if item.Status == "skipped" {
			skipped++
		}
		results = append(results, item)
	}
	if asJSON {
		if encodeResults(results, stdout) != 0 {
			return 2
		}
	} else {
		printRuns(results, stdout)
	}
	if failed > 0 {
		return 1
	}
	return 0
}
