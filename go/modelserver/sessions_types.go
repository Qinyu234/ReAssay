package modelserver

import "reassay/store"

type ReadReceipt struct {
	Path   string `json:"path"`
	Digest string `json:"digest,omitempty"`
	Bytes  int    `json:"bytes,omitempty"`
	Lines  int    `json:"lines,omitempty"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Via    string `json:"via"`
	Call   string `json:"call,omitempty"`
	Dir    bool   `json:"dir,omitempty"`
}

type SessionEvent struct {
	ID            string       `json:"id,omitempty"`
	Type          string       `json:"type,omitempty"`
	Dir           string       `json:"dir,omitempty"`
	Role          string       `json:"role,omitempty"`
	Content       string       `json:"content,omitempty"`
	ToolCalls     []ToolCall   `json:"tool_calls,omitempty"`
	ToolCallID    string       `json:"tool_call_id,omitempty"`
	FsSeq         int64        `json:"fs_seq,omitempty"`
	FsGroup       string       `json:"fs_group,omitempty"`
	ContextDigest string       `json:"context_digest,omitempty"`
	PrefixDigest  string       `json:"prefix_digest,omitempty"`
	Read          *ReadReceipt `json:"read,omitempty"`
	Usage         *Usage       `json:"usage,omitempty"`
	UserID        string       `json:"user_id,omitempty"`
	BaseSeq       int64        `json:"base_seq,omitempty"`
	RequestDigest string       `json:"request_digest,omitempty"`
}

type SessionSummary struct {
	ID        string `json:"id"`
	Project   string `json:"project"`
	Cwd       string `json:"cwd"`
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	CreatedAt int64  `json:"created_at"`
	Events    int    `json:"events"`
	Killed    bool   `json:"killed"`
}

type SessionView struct {
	SessionSummary
	Records []SessionEvent `json:"records"`
}

type CreateSessionRequest struct {
	Cwd      string `json:"cwd"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

type AppendSessionRequest struct {
	Events []AppendEventRequest `json:"events"`
}

type AppendEventRequest struct {
	ID         string       `json:"id,omitempty"`
	Type       string       `json:"type"`
	Dir        string       `json:"dir"`
	Role       string       `json:"role"`
	Content    string       `json:"content,omitempty"`
	ToolCallID string       `json:"tool_call_id,omitempty"`
	Read       *ReadReceipt `json:"read,omitempty"`
}

type KillSessionRequest struct {
	Reason string `json:"reason"`
}

type SendSessionRequest struct {
	ID            string            `json:"id,omitempty"`
	Prompt        string            `json:"prompt,omitempty"`
	System        string            `json:"system"`
	Tools         []Tool            `json:"tools,omitempty"`
	MaxTokens     int               `json:"max_tokens,omitempty"`
	Temperature   *float64          `json:"temperature,omitempty"`
	Stream        bool              `json:"stream,omitempty"`
	TimeoutMs     int               `json:"timeout_ms,omitempty"`
	Configuration *ConfigurationRef `json:"configuration,omitempty"`
}

func toStoreEvent(event AppendEventRequest) store.Event {
	out := store.Event{
		ID: event.ID, Type: event.Type, Dir: event.Dir, Role: event.Role,
		Content: event.Content, ToolCallID: event.ToolCallID,
	}
	if event.Read != nil {
		out.Read = &store.ReadRef{
			Path: event.Read.Path, Digest: event.Read.Digest, Bytes: event.Read.Bytes,
			Lines: event.Read.Lines, Offset: event.Read.Offset, Limit: event.Read.Limit,
			Via: event.Read.Via, Call: event.Read.Call, Dir: event.Read.Dir,
		}
	}
	return out
}
