package contextserver

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"reassay/agent"
	"reassay/filesystem"
	"reassay/llm"
	"reassay/localtoken"
	"reassay/modelserver"
	"reassay/store"
)

const (
	defaultExecMax = 8
	hardExecMax    = 32
)

type execRequest struct {
	Session  string `json:"session"`
	Prompt   string `json:"prompt,omitempty"`
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
	MaxSteps int    `json:"max_steps,omitempty"`
}

type execution struct {
	Call   string `json:"call"`
	Tool   string `json:"tool"`
	Exit   int    `json:"exit"`
	FsSeq  int64  `json:"fs_seq,omitempty"`
	Output string `json:"output,omitempty"`
}

type execUsage struct {
	Input      int `json:"input"`
	Cached     int `json:"cached,omitempty"`
	CacheWrite int `json:"cache_write,omitempty"`
	Output     int `json:"output"`
}

type execResponse struct {
	Session    string      `json:"session"`
	Text       string      `json:"text"`
	Steps      int         `json:"steps"`
	Stopped    string      `json:"stopped"`
	Records    int         `json:"records"`
	Reads      int         `json:"reads"`
	Executions []execution `json:"executions"`
	Usage      execUsage   `json:"usage"`
	Ms         int         `json:"ms"`
}

func (s *Server) handleExec(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "/v1/exec 只接受 POST")
		return
	}
	if !localtoken.Check(r, s.token) {
		writeError(w, http.StatusUnauthorized, "要带 Authorization: Bearer <token>；令牌在 .reassay/token")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "读请求体失败："+err.Error())
		return
	}
	var req execRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求体不是合法 JSON："+err.Error())
		return
	}
	if strings.TrimSpace(req.Session) == "" {
		writeError(w, http.StatusBadRequest, "缺 session：执行要落在一个会话里")
		return
	}
	if s.model == nil {
		writeError(w, http.StatusServiceUnavailable,
			"没有配置 modelserver：先启动 modelserver，再用 -model http://127.0.0.1:8790 指过来（令牌走 -model-token-file 或 $REASSAY_MODEL_TOKEN）。不配置就只能推导上下文，不能执行。")
		return
	}

	provider := firstNonEmpty(strings.TrimSpace(req.Provider), s.modelProvider)
	model := firstNonEmpty(strings.TrimSpace(req.Model), s.modelModel)
	if provider == "" || model == "" {
		writeError(w, http.StatusBadRequest, "缺 provider/model：请求里给，或启动 contextserver 时用 -provider / -model-name 给默认值")
		return
	}
	steps := req.MaxSteps
	if steps <= 0 {
		steps = defaultExecMax
	}
	if steps > hardExecMax {
		steps = hardExecMax
	}

	session, err := s.store.Load(req.Session)
	if err != nil {
		writeError(w, http.StatusNotFound, "没有这个会话："+req.Session)
		return
	}

	start := time.Now()
	beforeHead, _ := s.chain.Head()

	lastID := store.LastID(session.Events)
	newEvent := func(event store.Event) store.Event {
		event.ID = store.NewID()
		event.Parent = lastID
		if event.Time == 0 {
			event.Time = s.now().UnixMilli()
		}
		lastID = event.ID
		return event
	}

	if strings.TrimSpace(req.Prompt) != "" {
		event := newEvent(store.Event{Type: "message", Dir: "out", Role: "user", Content: req.Prompt})
		if err := session.Append(event); err != nil {
			writeError(w, http.StatusInternalServerError, "提问没写进会话："+err.Error())
			return
		}
	}

	messages := execHistory(session)
	tools := execTools()

	var (
		executions = make([]execution, 0)
		readsCount int
		usage      execUsage
		ttft       int
		text       string
		stopped    string
		taken      int
	)

	for round := 0; round < steps; round++ {
		context, err := s.Derive(session, 0)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		reply, err := s.model.Chat(r.Context(), modelserver.ChatRequest{
			ID:       modelserver.NewRequestID(),
			Provider: provider,
			Model:    model,
			System:   context.Text,
			Messages: messages,
			Tools:    tools,
		})
		if err != nil {
			writeError(w, http.StatusBadGateway, "模型调用失败："+err.Error())
			return
		}
		usage.Input += reply.Usage.Input
		usage.Cached += reply.Usage.CacheRead
		usage.CacheWrite += reply.Usage.CacheWrite
		usage.Output += reply.Usage.Output
		taken++
		if ttft == 0 {
			ttft = reply.TTFTMs
		}
		if strings.TrimSpace(reply.Text) != "" {
			text = reply.Text
		}

		if len(reply.ToolCalls) == 0 {
			elapsed := time.Since(start).Milliseconds()
			event := newEvent(store.Event{
				Type: "message", Dir: "in", Role: "assistant", Content: reply.Text,
				Ms: int(elapsed), TTFTMs: ttft,
				Input: usage.Input, Cached: usage.Cached,
				CacheWrite: usage.CacheWrite, Output: usage.Output,
			})
			if err := session.Append(event); err != nil {
				writeError(w, http.StatusInternalServerError, "回答没写进会话："+err.Error())
				return
			}
			stopped = "done"
			break
		}

		messages = append(messages, modelserver.Message{
			Role: "assistant", Text: reply.Text, ToolCalls: reply.ToolCalls,
		})
		batch := make([]store.Event, 0, 1+len(reply.ToolCalls)*3)
		batch = append(batch, newEvent(store.Event{
			Type: "message", Dir: "in", Role: "assistant", Content: reply.Text,
			ToolCalls: storeToolCalls(reply.ToolCalls),
		}))
		for _, call := range reply.ToolCalls {
			res := agent.Execute(
				r.Context(),
				agent.FS{Manager: s.fs},
				agent.Files{Manager: s.fs},
				llm.ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments},
			)

			if len(res.Todo) > 0 {
				batch = append(batch, newEvent(store.Event{
					Type: "todo", Dir: "in", Items: res.Todo,
				}))
			}
			for _, read := range res.Reads {
				ref := execReadRef(read)
				if ref.Call == "" {
					ref.Call = call.ID
				}
				batch = append(batch, newEvent(store.Event{
					Type: "read", Dir: "out", Read: &ref,
				}))
				readsCount++
			}

			modelText := agent.FormatForModel(res)
			toolEvent := store.Event{
				Type: "message", Dir: "out", Role: "tool",
				Content: modelText, ToolCallID: call.ID,
				FsSeq: res.Seq, FsChanged: res.Changed, FsGroup: res.Group,
			}
			for _, atom := range res.Atoms {
				toolEvent.FsAtoms = append(toolEvent.FsAtoms, store.AtomRef{
					Stage: atom.Stage, Seq: atom.Seq, Exit: atom.Exit, Skipped: atom.Skipped,
				})
			}
			batch = append(batch, newEvent(toolEvent))

			executions = append(executions, execution{
				Call: call.ID, Tool: call.Name, Exit: res.ExitCode,
				FsSeq: res.Seq, Output: res.Output,
			})
			messages = append(messages, modelserver.Message{
				Role: "tool", ToolCallID: call.ID, Text: modelText,
			})
		}

		if round == steps-1 {
			elapsed := time.Since(start).Milliseconds()
			last := &batch[len(batch)-1]
			last.Ms = int(elapsed)
			last.TTFTMs = ttft
			last.Input = usage.Input
			last.Cached = usage.Cached
			last.CacheWrite = usage.CacheWrite
			last.Output = usage.Output
		}
		if err := session.Append(batch...); err != nil {
			writeError(w, http.StatusInternalServerError, "执行结果没写进会话："+err.Error())
			return
		}
	}

	if stopped == "" {
		stopped = "max_steps"
	}
	records := 0
	if afterHead, err := s.chain.Head(); err == nil && afterHead > beforeHead {
		records = int(afterHead - beforeHead)
	}
	writeJSON(w, http.StatusOK, execResponse{
		Session: session.ID(), Text: text, Steps: taken, Stopped: stopped,
		Records: records, Reads: readsCount, Executions: executions,
		Usage: usage, Ms: int(time.Since(start).Milliseconds()),
	})
}

func execHistory(session *store.Session) []modelserver.Message {
	out := make([]modelserver.Message, 0, len(session.Events))
	for _, event := range session.Events {
		if event.Type != "message" {
			continue
		}
		switch event.Role {
		case "user":
			if strings.TrimSpace(event.Content) != "" {
				out = append(out, modelserver.Message{Role: "user", Text: event.Content})
			}
		case "assistant":
			if len(event.ToolCalls) > 0 || strings.TrimSpace(event.Content) == "" {
				continue
			}
			out = append(out, modelserver.Message{Role: "assistant", Text: event.Content})
		}
	}
	return out
}

func execTools() []modelserver.Tool {
	tools := agent.Tools()
	out := make([]modelserver.Tool, 0, len(tools))
	for _, tool := range tools {
		out = append(out, modelserver.Tool{
			Name: tool.Name, Description: tool.Description, Parameters: tool.Parameters,
		})
	}
	return out
}

func storeToolCalls(calls []modelserver.ToolCall) []store.ToolCall {
	out := make([]store.ToolCall, 0, len(calls))
	for _, call := range calls {
		out = append(out, store.ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments})
	}
	return out
}

func execReadRef(read filesystem.Read) store.ReadRef {
	return store.ReadRef{
		Path: read.Path, Digest: read.Digest, Bytes: read.Bytes, Lines: read.Lines,
		Offset: read.Offset, Limit: read.Limit, Via: read.Via, Call: read.Call, Dir: read.Dir,
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
