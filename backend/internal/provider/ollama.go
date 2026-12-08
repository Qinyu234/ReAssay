package provider

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gowebpki/jcs"
)

const (
	ProviderOllama         = "ollama"
	maxOllamaResponseBytes = 8 << 20
)

var ErrInvalidModelSpec = errors.New("provider: invalid model_spec")

type ModelSpec struct {
	Provider        string         `json:"provider"`
	EndpointID      string         `json:"endpoint_id"`
	ModelID         string         `json:"model_id"`
	ReasoningConfig map[string]any `json:"reasoning_config,omitempty"`
}

type Endpoint struct {
	EndpointID   string
	WireProtocol string
	BaseURL      string
	DataTier     string
	SecretRef    string
	Enabled      bool
}

type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	Name       string     `json:"name,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
}

type ToolCall struct {
	ID       string           `json:"id,omitempty"`
	Type     string           `json:"type,omitempty"`
	Function ToolCallFunction `json:"function"`
}

type ToolCallFunction struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters"`
}

type ollamaRequest struct {
	Model    string         `json:"model"`
	Messages []Message      `json:"messages"`
	Stream   bool           `json:"stream"`
	Tools    []Tool         `json:"tools,omitempty"`
	Think    any            `json:"think,omitempty"`
	Options  map[string]any `json:"options,omitempty"`
	Format   any            `json:"format,omitempty"`
}

type Prepared struct {
	Endpoint      Endpoint
	ModelSpec     ModelSpec
	Body          []byte
	PayloadSHA256 string
}

type ChatResponse struct {
	Role         string     `json:"role"`
	Content      string     `json:"content"`
	Thinking     string     `json:"thinking,omitempty"`
	ToolCalls    []ToolCall `json:"tool_calls,omitempty"`
	Model        string     `json:"model,omitempty"`
	Done         bool       `json:"done"`
	DoneReason   string     `json:"done_reason,omitempty"`
	PromptTokens int64      `json:"prompt_tokens,omitempty"`
	EvalTokens   int64      `json:"eval_tokens,omitempty"`
}

func PrepareOllama(endpoint Endpoint, spec ModelSpec, systemPrompt string, messages []Message, tools []Tool) (Prepared, error) {
	if spec.Provider != ProviderOllama {
		return Prepared{}, fmt.Errorf("%w: provider %q is not %q", ErrInvalidModelSpec, spec.Provider, ProviderOllama)
	}
	if strings.TrimSpace(spec.EndpointID) == "" || strings.TrimSpace(spec.ModelID) == "" {
		return Prepared{}, fmt.Errorf("%w: endpoint_id and model_id are required", ErrInvalidModelSpec)
	}
	if endpoint.EndpointID != spec.EndpointID {
		return Prepared{}, fmt.Errorf("%w: endpoint_id %q is not registered", ErrInvalidModelSpec, spec.EndpointID)
	}
	if !endpoint.Enabled {
		return Prepared{}, fmt.Errorf("%w: endpoint %q is disabled", ErrInvalidModelSpec, endpoint.EndpointID)
	}
	if endpoint.WireProtocol != "custom_adapter" {
		return Prepared{}, fmt.Errorf("%w: Ollama requires wire_protocol custom_adapter", ErrInvalidModelSpec)
	}
	if endpoint.SecretRef != "" {
		return Prepared{}, fmt.Errorf("%w: local Ollama does not accept a secret_ref", ErrInvalidModelSpec)
	}
	if err := validateLocalEndpoint(endpoint.BaseURL, endpoint.DataTier); err != nil {
		return Prepared{}, err
	}

	allMessages := make([]Message, 0, len(messages)+1)
	if strings.TrimSpace(systemPrompt) != "" {
		allMessages = append(allMessages, Message{Role: "system", Content: systemPrompt})
	}
	allMessages = append(allMessages, messages...)
	normalizedTools := make([]Tool, 0, len(tools))
	for _, tool := range tools {
		if tool.Type == "" {
			tool.Type = "function"
		}
		if tool.Type != "function" || strings.TrimSpace(tool.Function.Name) == "" || len(tool.Function.Parameters) == 0 || !json.Valid(tool.Function.Parameters) {
			return Prepared{}, fmt.Errorf("%w: invalid preset tool %q", ErrInvalidModelSpec, tool.Function.Name)
		}
		normalizedTools = append(normalizedTools, tool)
	}

	req := ollamaRequest{
		Model:    spec.ModelID,
		Messages: allMessages,
		Stream:   false,
		Tools:    normalizedTools,
		Think:    false,
	}
	if req.Tools == nil {
		req.Tools = []Tool{}
	}
	if value, ok := spec.ReasoningConfig["think"]; ok {
		req.Think = value
	}
	if value, ok := spec.ReasoningConfig["options"].(map[string]any); ok {
		req.Options = value
	}
	if value, ok := spec.ReasoningConfig["format"]; ok {
		req.Format = value
	}
	body, err := MarshalCanonical(req)
	if err != nil {
		return Prepared{}, fmt.Errorf("%w: marshal request: %w", ErrInvalidModelSpec, err)
	}
	digest := sha256.Sum256(body)
	return Prepared{
		Endpoint:      endpoint,
		ModelSpec:     spec,
		Body:          body,
		PayloadSHA256: hex.EncodeToString(digest[:]),
	}, nil
}

func (p Prepared) Chat(ctx context.Context, client *http.Client) (ChatResponse, error) {
	if client == nil {
		client = &http.Client{
			Timeout:       5 * time.Minute,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
		}
	}
	endpoint, err := ollamaChatURL(p.Endpoint.BaseURL)
	if err != nil {
		return ChatResponse{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(p.Body))
	if err != nil {
		return ChatResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return ChatResponse{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return ChatResponse{}, fmt.Errorf("provider: Ollama redirect refused: %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxOllamaResponseBytes+1))
	if err != nil {
		return ChatResponse{}, err
	}
	if len(body) > maxOllamaResponseBytes {
		return ChatResponse{}, errors.New("provider: Ollama response too large")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ChatResponse{}, fmt.Errorf("provider: Ollama %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	var wire struct {
		Error      string `json:"error"`
		Model      string `json:"model"`
		Done       bool   `json:"done"`
		DoneReason string `json:"done_reason"`
		Message    struct {
			Role      string `json:"role"`
			Content   string `json:"content"`
			Thinking  string `json:"thinking"`
			ToolCalls []struct {
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string          `json:"name"`
					Arguments json.RawMessage `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"message"`
		PromptTokens int64 `json:"prompt_eval_count"`
		EvalTokens   int64 `json:"eval_count"`
	}
	if err := json.Unmarshal(body, &wire); err != nil {
		return ChatResponse{}, fmt.Errorf("provider: decode Ollama response: %w", err)
	}
	if wire.Error != "" {
		return ChatResponse{}, errors.New("provider: Ollama: " + wire.Error)
	}
	out := ChatResponse{
		Role:         wire.Message.Role,
		Content:      wire.Message.Content,
		Thinking:     wire.Message.Thinking,
		Model:        wire.Model,
		Done:         wire.Done,
		DoneReason:   wire.DoneReason,
		PromptTokens: wire.PromptTokens,
		EvalTokens:   wire.EvalTokens,
		ToolCalls:    []ToolCall{},
	}
	if out.Role == "" {
		out.Role = "assistant"
	}
	for i, call := range wire.Message.ToolCalls {
		args, err := normalizeArguments(call.Function.Arguments)
		if err != nil {
			return ChatResponse{}, fmt.Errorf("provider: invalid tool arguments for %q: %w", call.Function.Name, err)
		}
		id := call.ID
		if id == "" {
			id = fmt.Sprintf("call_%d", i+1)
		}
		callType := call.Type
		if callType == "" {
			callType = "function"
		}
		out.ToolCalls = append(out.ToolCalls, ToolCall{
			ID:       id,
			Type:     callType,
			Function: ToolCallFunction{Name: call.Function.Name, Arguments: args},
		})
	}
	return out, nil
}

func normalizeArguments(raw json.RawMessage) (json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return json.RawMessage(`{}`), nil
	}
	if trimmed[0] == '"' {
		var encoded string
		if err := json.Unmarshal(trimmed, &encoded); err != nil {
			return nil, err
		}
		trimmed = []byte(encoded)
	}
	var object map[string]any
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.UseNumber()
	if err := decoder.Decode(&object); err != nil {
		return nil, err
	}
	if object == nil {
		object = map[string]any{}
	}
	return MarshalCanonical(object)
}

func validateLocalEndpoint(raw, dataTier string) error {
	if strings.TrimSpace(raw) == "" {
		return fmt.Errorf("%w: base_url is required", ErrInvalidModelSpec)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%w: base_url: %w", ErrInvalidModelSpec, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("%w: base_url scheme must be http or https", ErrInvalidModelSpec)
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("%w: base_url must not contain credentials, query, or fragment", ErrInvalidModelSpec)
	}
	host := strings.Trim(u.Hostname(), "[]")
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		return fmt.Errorf("%w: local Ollama requires a loopback base_url", ErrInvalidModelSpec)
	}
	switch dataTier {
	case "local_only", "private_approved":
	case "public_only":
		return fmt.Errorf("%w: local provider cannot use public_only data tier", ErrInvalidModelSpec)
	default:
		return fmt.Errorf("%w: unknown data_tier %q", ErrInvalidModelSpec, dataTier)
	}
	return nil
}

func ollamaChatURL(raw string) (string, error) {
	if err := validateLocalEndpoint(raw, "local_only"); err != nil {
		return "", err
	}
	u, _ := url.Parse(raw)
	path := strings.TrimRight(u.Path, "/")
	if strings.HasSuffix(path, "/api") {
		path += "/chat"
	} else {
		path += "/api/chat"
	}
	u.Path = path
	return u.String(), nil
}

func MarshalCanonical(value any) ([]byte, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return CanonicalJSON(raw)
}

func CanonicalJSON(raw []byte) ([]byte, error) { return jcs.Transform(raw) }
