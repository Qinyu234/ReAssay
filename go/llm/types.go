package llm

import (
	"encoding/json"
	"time"
)

type Message struct {
	Role       string
	Text       string
	ToolCalls  []ToolCall
	ToolCallID string
}

type ToolCall struct {
	ID        string
	Name      string
	Arguments string
}

type Tool struct {
	Name        string
	Description string
	Parameters  json.RawMessage
}

type Request struct {
	Provider    string
	Model       string
	System      string
	Messages    []Message
	Tools       []Tool
	MaxTokens   int
	Temperature *float64
}

type Usage struct {
	Input      int
	CacheRead  int
	CacheWrite int
	Output     int
	Reasoning  int
}

type Response struct {
	Text      string
	Usage     Usage
	ToolCalls []ToolCall
	Model     string
	TTFT      time.Duration
	Raw       []byte
}
