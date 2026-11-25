package store

import "errors"

const version = 1

var ErrKilled = errors.New("the session has already been killed")

type Event struct {
	Seq                   int64      `json:"seq"`
	Type                  string     `json:"type"`
	Time                  int64      `json:"time"`
	Dir                   string     `json:"dir,omitempty"`
	ID                    string     `json:"id,omitempty"`
	Parent                string     `json:"parent,omitempty"`
	UserID                string     `json:"user_id,omitempty"`
	BaseSeq               int64      `json:"base_seq,omitempty"`
	RequestDigest         string     `json:"request_digest,omitempty"`
	Role                  string     `json:"role,omitempty"`
	Content               string     `json:"content,omitempty"`
	Ms                    int        `json:"ms,omitempty"`
	TTFTMs                int        `json:"ttft_ms,omitempty"`
	Input                 int        `json:"input,omitempty"`
	Cached                int        `json:"cached,omitempty"`
	CacheWrite            int        `json:"cache_write,omitempty"`
	Output                int        `json:"output,omitempty"`
	FsSeq                 int64      `json:"fs_seq,omitempty"`
	FsChanged             []string   `json:"fs_changed,omitempty"`
	FsGroup               string     `json:"fs_group,omitempty"`
	FsAtoms               []AtomRef  `json:"fs_atoms,omitempty"`
	ToolCalls             []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID            string     `json:"tool_call_id,omitempty"`
	Items                 []TodoItem `json:"items,omitempty"`
	Read                  *ReadRef   `json:"read,omitempty"`
	Configuration         string     `json:"configuration,omitempty"`
	ConfigurationRevision int64      `json:"configuration_revision,omitempty"`
	ConfigurationDigest   string     `json:"config_digest,omitempty"`
	ContextDigest         string     `json:"context_digest,omitempty"`
	PrefixDigest          string     `json:"prefix_digest,omitempty"`
	Operation             *Operation `json:"operation,omitempty"`
	TraceID               string     `json:"trace_id,omitempty"`
	SpanID                string     `json:"span_id,omitempty"`
	Reasoning             int        `json:"reasoning,omitempty"`
	CostUSD               float64    `json:"cost_usd,omitempty"`
	PriceVersion          string     `json:"price_version,omitempty"`
	Priced                *bool      `json:"priced,omitempty"`
	Compact               *Compact   `json:"compact,omitempty"`
	Child                 string     `json:"child,omitempty"`
	Depth                 int        `json:"depth,omitempty"`
	Persona               string     `json:"persona,omitempty"`
	PersonaRevision       int64      `json:"persona_revision,omitempty"`
	PersonaDigest         string     `json:"persona_digest,omitempty"`
	Tools                 []string   `json:"tools,omitempty"`
	Capability            string     `json:"capability,omitempty"`
	Warning               string     `json:"warning,omitempty"`
}
type Compact struct {
	FromSeq  int    `json:"from_seq"`
	ToSeq    int    `json:"to_seq"`
	KeepLast int    `json:"keep_last"`
	Summary  string `json:"summary"`
}
type Operation struct {
	ID              string   `json:"id"`
	Kind            string   `json:"kind"`
	Tool            string   `json:"tool"`
	Path            string   `json:"path,omitempty"`
	Command         string   `json:"command,omitempty"`
	Reversibility   string   `json:"reversibility"`
	Writes          bool     `json:"writes,omitempty"`
	NeedsCheckpoint bool     `json:"needs_checkpoint,omitempty"`
	Residuals       []string `json:"residuals,omitempty"`
	Reason          string   `json:"reason,omitempty"`
	Denied          bool     `json:"denied,omitempty"`
	TraceID         string   `json:"trace_id,omitempty"`
	SpanID          string   `json:"span_id,omitempty"`
}
type ReadRef struct {
	Path   string `json:"path"`
	Digest string `json:"digest"`
	Bytes  int    `json:"bytes,omitempty"`
	Lines  int    `json:"lines,omitempty"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Via    string `json:"via"`
	Call   string `json:"call,omitempty"`
	Dir    bool   `json:"dir,omitempty"`
}
type TodoItem struct {
	Content string `json:"content"`
	Status  string `json:"status"`
}
