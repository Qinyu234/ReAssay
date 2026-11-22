package modelserver

// /v1/chat：一次模型调用。
//
// 两件在这里做完的事，别的层做不了：
//
//   - **幂等**：请求带 id，同一个 id 再发一次不会重新调厂商、不会重复计费，
//     而是回放上次的结果。回执落在 <root>/requests/<sha256(id)>.json。同一个
//     id 带不同的内容再发一次是调用方的 bug，回 409，不猜。
//   - **座位**：同一厂商同时在飞的调用有上限。等不到座位就等，等到 context
//     结束为止；不静默排队到天荒地老，也不直接 429 让调用方自己退避。
//
// 流式的形状（自己定的，只有本仓库的调用方要看）：
//
//	data: {"delta":"…"}\n\n      一次文本片段
//	data: {"done":true,"response":{…}}\n\n   收尾，带完整回执
//	data: {"error":"…"}\n\n      出错（此时也结束，不再有 done）
//
// 回放一段流式请求时，如果回执里存了片段就原样重放；没存（旧回执或非流式
// 请求）就整段当一片发出去。这说明白：回放保证的是**内容**，不是当时的分片节奏。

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
	"time"

	"reassay/llm"
	"reassay/localtoken"
)

// maxBody 是一次请求体的上限。消息可以很长，但 16MB 之后一定是搞错了。
const maxBody = 16 << 20

// Message 是对外的消息形状。字段与 llm.Message 平行，json 名固定下来，
// 因为它是跨进程契约。
type Message struct {
	Role       string     `json:"role"`
	Text       string     `json:"text,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// ToolCall 是模型要求的一次工具调用。Arguments 是**原样**的 JSON 字符串。
type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Tool 是注册给模型的工具定义。
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

// ChatRequest 是一次调用。
type ChatRequest struct {
	// ID 是幂等键。必填：没有它就不知道「再发一次」是同一次还是新的一次。
	ID          string    `json:"id"`
	Provider    string    `json:"provider"`
	Model       string    `json:"model"`
	System      string    `json:"system,omitempty"`
	Messages    []Message `json:"messages,omitempty"`
	Tools       []Tool    `json:"tools,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature *float64  `json:"temperature,omitempty"`
	// Stream 只要流式回传，不进幂等摘要：同一次调用重发时换个传输方式
	// 不该算改内容。
	Stream bool `json:"stream,omitempty"`
	// TimeoutMs 是这次调用的超时。0 表示不额外设，用连接本身的超时。
	TimeoutMs int `json:"timeout_ms,omitempty"`
}

// Usage 是统一后的用量，与 llm.Usage 同构。
type Usage struct {
	Input      int `json:"input"`
	CacheRead  int `json:"cache_read,omitempty"`
	CacheWrite int `json:"cache_write,omitempty"`
	Output     int `json:"output"`
}

// ChatResponse 是一次调用的结果，也是回执里存的东西。
type ChatResponse struct {
	ID        string     `json:"id"`
	Text      string     `json:"text,omitempty"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	Usage     Usage      `json:"usage"`
	Model     string     `json:"model,omitempty"`
	TTFTMs    int        `json:"ttft_ms,omitempty"`
	Ms        int        `json:"ms"`
	// Replayed 表示这次没有真的调厂商：结果是以前同一个 id 的回执。
	Replayed bool `json:"replayed,omitempty"`
	// Warning 是「回答是好的，但有一件记账的事没做成」。它不改变状态码。
	Warning string `json:"warning,omitempty"`
}

// Receipt 是一条持久化的回执。
type Receipt struct {
	ID       string       `json:"id"`
	Digest   string       `json:"digest"`
	Response ChatResponse `json:"response"`
	Deltas   []string     `json:"deltas,omitempty"`
	At       int64        `json:"at"`
}

// errConflict 是「同一个 id，不同的内容」。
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
		// 同一个 id 已经有人在跑：等它的结果，不重复发一次。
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

	ctx := r.Context()
	if req.TimeoutMs > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(req.TimeoutMs)*time.Millisecond)
		defer cancel()
	}

	var response *ChatResponse
	var deltas []string
	if req.Stream {
		// 流式要把头先写出去，片段才能真的边收边发。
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
			s.finish(req.ID, flight, nil, err)
			writeEvent(w, map[string]any{"error": err.Error()})
			if flusher != nil {
				flusher.Flush()
			}
			return
		}
		s.publish(req, digest, response, deltas, flight)
		writeEvent(w, map[string]any{"done": true, "response": response})
		if flusher != nil {
			flusher.Flush()
		}
		return
	}

	response, deltas, err = s.call(ctx, req, nil)
	if err != nil {
		s.finish(req.ID, flight, nil, err)
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	s.publish(req, digest, response, deltas, flight)
	writeJSON(w, http.StatusOK, response)
}

// publish 把回执落盘、叫醒等待者。落盘失败不打断回答：回答已经花过钱了，
// 丢掉的只能是「下次能回放」，这件事必须在响应里说出来。
func (s *Server) publish(req ChatRequest, digest string, response *ChatResponse, deltas []string, flight *flight) {
	receipt := &Receipt{ID: req.ID, Digest: digest, Response: *response, Deltas: deltas, At: s.now().UnixMilli()}
	if err := s.saveReceipt(receipt); err != nil {
		response.Warning = "回执没存下来，同一个 id 重发会重新调厂商：" + err.Error()
	}
	s.finish(req.ID, flight, receipt, nil)
}

// call 真正调一次厂商。座位在这里占，用量在这里记。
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
		// 失败的调用也记：超时和半截流都可能已经产生费用。
		_ = s.usage.append(UsageLine{
			At: s.now().UnixMilli(), ID: req.ID, Provider: req.Provider, Model: req.Model,
			Ms: took, Error: err.Error(),
		})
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
		},
		Model:  answer.Model,
		TTFTMs: int(answer.TTFT.Milliseconds()),
		Ms:     took,
	}
	if err := s.usage.append(UsageLine{
		At: s.now().UnixMilli(), ID: req.ID, Provider: req.Provider, Model: response.Model,
		Ms: took, TTFTMs: response.TTFTMs,
		Input: response.Usage.Input, CacheRead: response.Usage.CacheRead,
		CacheWrite: response.Usage.CacheWrite, Output: response.Usage.Output,
	}); err != nil {
		response.Warning = err.Error()
	}
	return response, deltas, nil
}

// emit 回放一条回执：JSON 或 SSE，取决于调用方这次要不要流。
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

// writeEvent 写一帧 SSE。
func writeEvent(w http.ResponseWriter, payload any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "data: %s\n\n", raw)
}

// requestDigest 是幂等比较用的摘要。Stream/TimeoutMs 不进摘要：换个传输
// 方式或换个超时不改变「这是不是同一次调用」。
func requestDigest(req ChatRequest) string {
	probe := req
	probe.Stream = false
	probe.TimeoutMs = 0
	raw, err := json.Marshal(probe)
	if err != nil {
		// 结构体全是可序列化字段，走不到这里；真走到了就退化成「每次都是
		// 新内容」，宁可多调一次也不要把两次不同的调用混成一次。
		raw = []byte(fmt.Sprintf("%#v", probe))
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// receiptPath 用 id 的摘要做文件名：id 来自调用方，不能直接拼进路径。
func (s *Server) receiptPath(id string) string {
	sum := sha256.Sum256([]byte(id))
	return filepath.Join(s.root, "requests", hex.EncodeToString(sum[:])+".json")
}

// loadReceipt 读回执。返回 ok=false 表示没有。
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

// saveReceipt 原子地写一条回执：先写临时文件再改名，崩在中间不会留下半条。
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

// begin 决定这次请求是「自己跑」还是「等别人跑完」还是「直接回放」。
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
	// 上面释放过锁：有可能刚好有人抢在前面建了 flight。
	if running, ok := s.flight[id]; ok {
		return nil, false, running, nil
	}
	pending = &flight{done: make(chan struct{})}
	s.flight[id] = pending
	return nil, true, pending, nil
}

// finish 公布结果并叫醒等待者。回执为 nil 表示这次失败，不缓存失败：
// 故障可能是暂时的，缓存一个错误会让重试永远失败。
func (s *Server) finish(id string, flight *flight, receipt *Receipt, err error) {
	flight.receipt, flight.err = receipt, err
	s.mu.Lock()
	delete(s.flight, id)
	s.mu.Unlock()
	close(flight.done)
}

// toLLM / fromLLM 是边界上的两个转换。跨进程契约的 json 名和 llm 的内部
// 结构分开演进，转换只此一处。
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

// fromLLMTools 把厂商回报的调用转成对外形状。id 可能为空（有些厂商不报），
// 空就空着：编一个假的会让会话日志里的对应关系变成谎话。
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
