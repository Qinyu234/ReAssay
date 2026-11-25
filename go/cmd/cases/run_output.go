package main

import (
	"fmt"
	"io"
	"strings"
)

func printRuns(results []outcome, stdout io.Writer) {
	failed, skipped := 0, 0
	for _, item := range results {
		fmt.Fprintf(stdout, "%-8s %-24s %-7s %6d ms  %s\n", item.Status, item.ID, item.Lang, item.Elapsed, item.Title)
		if item.Error != "" && item.Status != "skipped" {
			fmt.Fprintf(stdout, "         %s\n", strings.ReplaceAll(item.Error, "\n", "\n         "))
		}
		failed += boolCount(item.Status == "failed")
		skipped += boolCount(item.Status == "skipped")
	}
	fmt.Fprintf(stdout, "\n%d fixtures, %d passed, %d failed, %d skipped\n", len(results), len(results)-failed-skipped, failed, skipped)
}

func boolCount(value bool) int {
	if value {
		return 1
	}
	return 0
}
