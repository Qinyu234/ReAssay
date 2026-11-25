package cases

import "time"

type Report struct {
	ID       string          `json:"id"`
	Lang     string          `json:"lang"`
	Title    string          `json:"title"`
	Status   string          `json:"status"`
	Variant  string          `json:"variant,omitempty"`
	Commands []CommandResult `json:"commands,omitempty"`
	Elapsed  time.Duration   `json:"elapsed"`
}

type CommandResult struct {
	Name     string `json:"name"`
	Program  string `json:"program"`
	Status   string `json:"status"`
	ExitCode int    `json:"exit_code,omitempty"`
	Output   string `json:"output,omitempty"`
}
