package agent

import (
	"time"

	"reassay/filesystem"
	"reassay/llm"
)

type Result struct {
	Output    string
	ExitCode  int
	Truncated bool
	FullPath  string
	Wall      time.Duration

	Seq     int64
	Changed []string
	Group   string
	Atoms   []filesystem.Atom
	Cwd     string
	Reads   []filesystem.Read
	Todo    []TodoItem
}

type Runner struct {
	Client          *llm.Client
	Exec            Executor
	Tools           Toolbox
	MaxSteps        int
	MaxOutputTokens int
	OnText          func(string)
	OnTool          func(call llm.ToolCall, res Result)

	Transcript []llm.Message
}
