package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"reassay/cases"
)

type outcome struct {
	ID       string                `json:"id"`
	Lang     string                `json:"lang"`
	Title    string                `json:"title"`
	Status   string                `json:"status"`
	Variant  string                `json:"variant,omitempty"`
	Commands []cases.CommandResult `json:"commands,omitempty"`
	Elapsed  int64                 `json:"elapsed_ms"`
	Error    string                `json:"error,omitempty"`
}

func validatedOutcome(plan cases.Plan) outcome {
	return outcome{ID: plan.ID, Lang: plan.Lang, Title: plan.Title, Status: "validated"}
}

func encodeResults(results []outcome, stdout io.Writer) int {
	if err := json.NewEncoder(stdout).Encode(results); err != nil {
		fmt.Fprintln(os.Stderr, "cases:", err)
		return 2
	}
	return 0
}

func elapsedSince(started time.Time) int64 {
	return time.Since(started).Milliseconds()
}
