package modelserver

import (
	"encoding/json"
	"time"

	"reassay/llm"
)

type Message struct {
	Role       string     `json:"role"`
	Text       string     `json:"text,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

type ChatRequest struct {
	ID            string            `json:"id"`
	Provider      string            `json:"provider"`
	Model         string            `json:"model"`
	System        string            `json:"system,omitempty"`
	Messages      []Message         `json:"messages,omitempty"`
	Tools         []Tool            `json:"tools,omitempty"`
	MaxTokens     int               `json:"max_tokens,omitempty"`
	Temperature   *float64          `json:"temperature,omitempty"`
	Stream        bool              `json:"stream,omitempty"`
	TimeoutMs     int               `json:"timeout_ms,omitempty"`
	Configuration *ConfigurationRef `json:"configuration,omitempty"`
	ContextDigest string            `json:"context_digest,omitempty"`
	binding       *ConfigurationBinding
	sessionID     string
	endpoint      string
	client        *llm.Client
}

type Usage struct {
	Input      int `json:"input"`
	CacheRead  int `json:"cache_read,omitempty"`
	CacheWrite int `json:"cache_write,omitempty"`
	Output     int `json:"output,omitempty"`
	Reasoning  int `json:"reasoning,omitempty"`
}

type ChatResponse struct {
	ID            string                `json:"id"`
	Text          string                `json:"text,omitempty"`
	ToolCalls     []ToolCall            `json:"tool_calls,omitempty"`
	Usage         Usage                 `json:"usage"`
	Model         string                `json:"model,omitempty"`
	TTFTMs        int                   `json:"ttft_ms,omitempty"`
	Ms            int                   `json:"ms"`
	Replayed      bool                  `json:"replayed,omitempty"`
	Warning       string                `json:"warning,omitempty"`
	Configuration *ConfigurationBinding `json:"configuration,omitempty"`
	ContextDigest string                `json:"context_digest,omitempty"`
}

type Receipt struct {
	SessionID string       `json:"session_id,omitempty"`
	ID        string       `json:"id"`
	Digest    string       `json:"digest"`
	Response  ChatResponse `json:"response"`
	Deltas    []string     `json:"deltas,omitempty"`
	At        int64        `json:"at"`
}

type UsageLine struct {
	At                    int64  `json:"at"`
	ID                    string `json:"id"`
	Provider              string `json:"provider"`
	Model                 string `json:"model"`
	Configuration         string `json:"configuration,omitempty"`
	ConfigurationRevision int64  `json:"configuration_revision,omitempty"`
	ConfigurationDigest   string `json:"configuration_digest,omitempty"`
	ContextDigest         string `json:"context_digest,omitempty"`
	Ms                    int    `json:"ms"`
	TTFTMs                int    `json:"ttft_ms,omitempty"`
	Input                 int    `json:"input"`
	CacheRead             int    `json:"cache_read,omitempty"`
	CacheWrite            int    `json:"cache_write,omitempty"`
	Output                int    `json:"output"`
	Reasoning             int    `json:"reasoning,omitempty"`
	Error                 string `json:"error,omitempty"`
}

func NewRequestID() string { return randomID() }

func randomID() string {
	raw, err := randomBytes(16)
	if err != nil {
		return fallbackID()
	}
	return encodeID(raw)
}

func fallbackID() string {
	return formatID(time.Now().UnixNano(), time.Now().Unix())
}
