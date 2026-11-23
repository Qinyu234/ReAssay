package modelserver

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"reassay/llm"
	"reassay/localtoken"
	"reassay/telemetry"
)

const maxBody = 16 << 20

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
}

type Usage struct {
	Input      int `json:"input"`
	CacheRead  int `json:"cache_read,omitempty"`
	CacheWrite int `json:"cache_write,omitempty"`
	Output     int `json:"output"`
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
	ID       string       `json:"id"`
	Digest   string       `json:"digest"`
	Response ChatResponse `json:"response"`
	Deltas   []string     `json:"deltas,omitempty"`
	At       int64        `json:"at"`
}

var errConflict = errors.New("这个请求 id 已经用于另一份不同的内容")

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "/v1/chat 只接受 POST")
		return
	}
	if !localtoken.Check(r, s.token) {
		writeError(w, http.StatusUnauthorized, "要带 Authorization: Bearer <token>；令牌在状态目录的 token 文件里")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "读请求体失败："+err.Error())
		return
	}
	if len(raw) > maxBody {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("请求体超过 %d 字节；这不是一次正常调用", maxBody))
		return
	}
	var req ChatRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求体不是合法 JSON："+err.Error())
		return
	}
	if req.ID == "" {
		writeError(w, http.StatusBadRequest, "缺 id：它是幂等键，没有它就没法保证「重发一次不会被计两次费」")
		return
	}
	if req.ContextDigest != "" && !validContextDigest(req.ContextDigest) {
		writeError(w, http.StatusBadRequest, "context_digest 必须是 64 位小写十六进制")
		return
	}
	if err := s.bindChat(&req); err != nil {
		writeBindingError(w, err)
		return
	}
	if req.Provider == "" {
		writeError(w, http.StatusBadRequest, "缺 provider：它决定用哪把密钥、占哪个厂商的座位")
		return
	}
	if req.Model == "" {
		writeError(w, http.StatusBadRequest, "缺 model：厂商那边的模型名，原样传过去")
		return
	}
	if len(req.Messages) == 0 && req.System == "" {
		writeError(w, http.StatusBadRequest, "没有消息可发（messages 与 system 都是空的）")
		return
	}

	digest := requestDigest(req)
	replay, leader, flight, err := s.begin(req.ID, digest)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, errConflict) {
			status = http.StatusConflict
		}
		writeError(w, status, err.Error())
		return
	}
	if replay != nil {
		replay.Response.Replayed = true
		s.emit(w, req, replay.Response, replay.Deltas)
		return
	}

	if !leader {
		<-flight.done
		if flight.err != nil {
			writeError(w, http.StatusBadGateway, flight.err.Error())
			return
		}
		response := flight.receipt.Response
		response.Replayed = true
		s.emit(w, req, response, flight.receipt.Deltas)
		return
	}

	attrs := []attribute.KeyValue{
		attribute.String("gen_ai.provider.name", req.Provider),
		attribute.String("gen_ai.request.model", req.Model),
		attribute.String("gen_ai.request.stream", strconv.FormatBool(req.Stream)),
	}
	if req.Configuration != nil && req.Configuration.ID != "" {
		attrs = append(attrs, attribute.String("reassay.configuration_id", req.Configuration.ID))
	}
	ctx, span := telemetry.From(r.Context()).Start(r.Context(), "model.chat", trace.SpanKindServer, attrs...)
	defer span.End()

	if req.TimeoutMs > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(req.TimeoutMs)*time.Millisecond)
		defer cancel()
	}

	var response *ChatResponse
	var deltas []string
	if req.Stream {
		header := w.Header()
		header.Set("Content-Type", "text/event-stream; charset=utf-8")
		header.Set("Cache-Control", "no-store")
		header.Set("X-Accel-Buffering", "no")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)
		response, deltas, err = s.call(ctx, req, func(delta string) {
			writeEvent(w, map[string]any{"delta": delta})
			if flusher != nil {
				flusher.Flush()
			}
		})
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			s.finish(req.ID, flight, nil, err)
			writeEvent(w, map[string]any{"error": err.Error()})
			if flusher != nil {
				flusher.Flush()
			}
			return
		}
		span.SetStatus(codes.Ok, "")
		s.publish(req, digest, response, deltas, flight)
		writeEvent(w, map[string]any{"done": true, "response": response})
		if flusher != nil {
			flusher.Flush()
		}
		return
	}

	response, deltas, err = s.call(ctx, req, nil)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		s.finish(req.ID, flight, nil, err)
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	span.SetStatus(codes.Ok, "")
	s.publish(req, digest, response, deltas, flight)
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) publish(req ChatRequest, digest string, response *ChatResponse, deltas []string, flight *flight) {
	receipt := &Receipt{ID: req.ID, Digest: digest, Response: *response, Deltas: deltas, At: s.now().UnixMilli()}
	if err := s.saveReceipt(receipt); err != nil {
		response.Warning = "回执没存下来，同一个 id 重发会重新调厂商：" + err.Error()
	}
	s.finish(req.ID, flight, receipt, nil)
}

func (s *Server) call(ctx context.Context, req ChatRequest, onDelta func(string)) (*ChatResponse, []string, error) {
	release, err := s.takeSeat(ctx, req.Provider)
	if err != nil {
		return nil, nil, err
	}
	defer release()

	lreq := llm.Request{
		Provider:    req.Provider,
		Model:       req.Model,
		System:      req.System,
		Messages:    toLLM(req.Messages),
		Tools:       toLLMTools(req.Tools),
		MaxTokens:   req.MaxTokens,
		Temperature: req.Temperature,
	}
	start := s.now()
	var deltas []string
	var answer *llm.Response
	if req.Stream {
		answer, err = llm.Stream(ctx, s.client, lreq, func(delta string) {
			deltas = append(deltas, delta)
			if onDelta != nil {
				onDelta(delta)
			}
		})
	} else {
		answer, err = llm.Call(ctx, s.client, lreq)
	}
	took := int(s.now().Sub(start).Milliseconds())

	if err != nil {
		line := s.usageLine(req, req.Model, took)
		line.Error = err.Error()
		_ = s.usage.append(line)
		return nil, deltas, err
	}

	response := &ChatResponse{
		ID:        req.ID,
		Text:      answer.Text,
		ToolCalls: fromLLMTools(answer.ToolCalls),
		Usage: Usage{
			Input:      answer.Usage.Input,
			CacheRead:  answer.Usage.CacheRead,
			CacheWrite: answer.Usage.CacheWrite,
			Output:     answer.Usage.Output,
			Reasoning:  answer.Usage.Reasoning,
		},
		Model:         answer.Model,
		TTFTMs:        int(answer.TTFT.Milliseconds()),
		Ms:            took,
		Configuration: req.binding,
		ContextDigest: req.ContextDigest,
	}
	line := s.usageLine(req, response.Model, took)
	line.TTFTMs = response.TTFTMs
	line.Input = response.Usage.Input
	line.CacheRead = response.Usage.CacheRead
	line.CacheWrite = response.Usage.CacheWrite
	line.Output = response.Usage.Output
	line.Reasoning = response.Usage.Reasoning
	if err := s.usage.append(line); err != nil {
		response.Warning = err.Error()
	}
	return response, deltas, nil
}

func (s *Server) usageLine(req ChatRequest, model string, took int) UsageLine {
	line := UsageLine{
		At:       s.now().UnixMilli(),
		ID:       req.ID,
		Provider: req.Provider,
		Model:    model,
		Ms:       took,
	}
	if req.binding != nil {
		line.Configuration = req.binding.ID
		line.ConfigurationRevision = req.binding.Revision
		line.ConfigurationDigest = req.binding.Digest
	}
	line.ContextDigest = req.ContextDigest
	return line
}

func (s *Server) emit(w http.ResponseWriter, req ChatRequest, response ChatResponse, deltas []string) {
	if !req.Stream {
		writeJSON(w, http.StatusOK, response)
		return
	}
	header := w.Header()
	header.Set("Content-Type", "text/event-stream; charset=utf-8")
	header.Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	if len(deltas) == 0 && response.Text != "" {
		deltas = []string{response.Text}
	}
	for _, delta := range deltas {
		writeEvent(w, map[string]any{"delta": delta})
		if flusher != nil {
			flusher.Flush()
		}
	}
	writeEvent(w, map[string]any{"done": true, "response": response})
	if flusher != nil {
		flusher.Flush()
	}
}

func writeEvent(w http.ResponseWriter, payload any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "data: %s\n\n", raw)
}

func requestDigest(req ChatRequest) string {
	probe := req
	probe.Stream = false
	probe.TimeoutMs = 0
	raw, err := json.Marshal(probe)
	if err != nil {
		raw = []byte(fmt.Sprintf("%#v", probe))
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func (s *Server) receiptPath(id string) string {
	sum := sha256.Sum256([]byte(id))
	return filepath.Join(s.root, "requests", hex.EncodeToString(sum[:])+".json")
}

func (s *Server) loadReceipt(id string) (*Receipt, bool, error) {
	raw, err := os.ReadFile(s.receiptPath(id))
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("modelserver: 读回执失败：%w", err)
	}
	var receipt Receipt
	if err := json.Unmarshal(raw, &receipt); err != nil {
		return nil, false, fmt.Errorf("modelserver: 回执坏了（%s）：%w", id, err)
	}
	return &receipt, true, nil
}

func (s *Server) saveReceipt(receipt *Receipt) error {
	raw, err := json.Marshal(receipt)
	if err != nil {
		return err
	}
	path := s.receiptPath(receipt.ID)
	tmp, err := os.CreateTemp(filepath.Dir(path), ".receipt-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Chmod(name, 0o600); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		os.Remove(name)
		return err
	}
	return nil
}

func (s *Server) begin(id, digest string) (replay *Receipt, leader bool, pending *flight, err error) {
	s.mu.Lock()
	running, ok := s.flight[id]
	s.mu.Unlock()
	if ok {
		return nil, false, running, nil
	}

	cached, found, err := s.loadReceipt(id)
	if err != nil {
		return nil, false, nil, err
	}
	if found {
		if cached.Digest != digest {
			return nil, false, nil, errConflict
		}
		return cached, false, nil, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if running, ok := s.flight[id]; ok {
		return nil, false, running, nil
	}
	pending = &flight{done: make(chan struct{})}
	s.flight[id] = pending
	return nil, true, pending, nil
}

func (s *Server) finish(id string, flight *flight, receipt *Receipt, err error) {
	flight.receipt, flight.err = receipt, err
	s.mu.Lock()
	delete(s.flight, id)
	s.mu.Unlock()
	close(flight.done)
}

func toLLM(messages []Message) []llm.Message {
	out := make([]llm.Message, 0, len(messages))
	for _, message := range messages {
		item := llm.Message{Role: message.Role, Text: message.Text, ToolCallID: message.ToolCallID}
		for _, call := range message.ToolCalls {
			item.ToolCalls = append(item.ToolCalls, llm.ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments})
		}
		out = append(out, item)
	}
	return out
}

func fromLLMTools(calls []llm.ToolCall) []ToolCall {
	out := make([]ToolCall, 0, len(calls))
	for _, call := range calls {
		out = append(out, ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments})
	}
	return out
}

func toLLMTools(tools []Tool) []llm.Tool {
	out := make([]llm.Tool, 0, len(tools))
	for _, tool := range tools {
		out = append(out, llm.Tool{Name: tool.Name, Description: tool.Description, Parameters: tool.Parameters})
	}
	return out
}
