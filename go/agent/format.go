package agent

import (
	"encoding/json"
	"fmt"
	"strings"

	"reassay/llm"
)

func parseCommand(raw string) (string, error) {
	var args struct {
		Command string `json:"command"`
	}
	if err := json.Unmarshal([]byte(raw), &args); err != nil {
		return "", err
	}
	if strings.TrimSpace(args.Command) == "" {
		return "", fmt.Errorf("command is empty")
	}
	return args.Command, nil
}

func formatForModel(res Result) string {
	var b strings.Builder
	b.WriteString(res.Output)
	if res.Truncated {
		b.WriteString("\n\n")
		b.WriteString(truncateNote)
	}
	if res.ExitCode != 0 {
		fmt.Fprintf(&b, "\n\n[exit code %d]", res.ExitCode)
	}
	return b.String()
}

func FormatForModel(res Result) string { return formatForModel(res) }
