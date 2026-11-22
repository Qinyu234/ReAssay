package contextserver

// /v1/exec：API 返回的「接下来该执行什么」，由会话推导而来。
//
// 一次请求不是「建议下一步」，而是把这一步真的做完：推导上下文、问 modelserver
// 要动作、用 agent.Execute 经 filesystem 执行（kernel 写门尚未接入，M1 待迁入）、把
// 工具结果和读凭据记回会话、再拿新的上下文问下一步。直到模型给出一段不带工具
// 调用的回答，或者步数用完。
//
// 两件事要诚实：
//
//   - 历史只回放 user/assistant 的**文本**消息。上一轮留在会话里的 tool 事件
//     不拼回协议消息：tool_call_id 必须和同一轮的 assistant tool_calls 成对，
//     而跨请求保存的只是结果，配不上调用；拼错比不拼更坏，模型会以为工具
//     结果对应另一次调用。
//   - max_steps 用完不是静默截断：回应里 stopped 是 max_steps，已经发生的
//     步骤与执行结果都在，调用方看得见它停在哪。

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
	// defaultExecMax 是一次 /v1/exec 的默认来回数。照 agent.Runner 的量级：
	// 超过这个数，通常说明模型在原地打转。
	defaultExecMax = 8
	// hardExecMax 是硬上限。请求里写再大也夹到这里：一次 HTTP 调用不该
	// 变成一条停不下来的循环。
	hardExecMax = 32
)

// execRequest 是 POST /v1/exec 的请求体。
type execRequest struct {
	Session  string `json:"session"`
	Prompt   string `json:"prompt,omitempty"`
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
	MaxSteps int    `json:"max_steps,omitempty"`
}

// execution 是一次工具调用在回应里的样子。output 是模型看到的那一段
// （已经过截断）；fs_seq 是它写进链的最后一条，0 表示没改世界。
type execution struct {
	Call   string `json:"call"`
	Tool   string `json:"tool"`
	Exit   int    `json:"exit"`
	FsSeq  int64  `json:"fs_seq,omitempty"`
	Output string `json:"output,omitempty"`
}

// execUsage 是这次请求里所有模型调用的合计。
type execUsage struct {
	Input      int `json:"input"`
	Cached     int `json:"cached,omitempty"`
	CacheWrite int `json:"cache_write,omitempty"`
	Output     int `json:"output"`
}

// execResponse 是 /v1/exec 的回应。
type execResponse struct {
	Session    string      `json:"session"`
	Text       string      `json:"text"`
	Steps      int         `json:"steps"`
	Stopped    string      `json:"stopped"` // done / max_steps
	Records    int         `json:"records"`
	Reads      int         `json:"reads"`
	Executions []execution `json:"executions"`
	Usage      execUsage   `json:"usage"`
	Ms         int         `json:"ms"`
}

// handleExec 驱动一次「推导上下文 → 执行 → 推导上下文」的循环，回应是模型要求执行的东西。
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

	// 事件按造成事情的顺序串成条目链：Parent 指向上一条。工具结果与读凭据
	// 都挂在这条链上，和 cmd/msg 的形状一致。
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

	// 提问先 append 进会话，再推导：目标（最近一条用户消息）必须包含这一次的 prompt。
	if strings.TrimSpace(req.Prompt) != "" {
		event := newEvent(store.Event{Type: "message", Dir: "out", Role: "user", Content: req.Prompt})
		if err := session.Append(event); err != nil {
			writeError(w, http.StatusInternalServerError, "提问没写进会话："+err.Error())
			return
		}
	}

	// 历史只取文本：原因见文件头。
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
			// 已经发生的步骤留在会话与链上；这一轮的模型调用没成，不能编一个
			// 假的回答，也不能把已经发生的执行说成没发生。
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

			// 清单属于会话，紧挨着造成它的调用写；它不落世界。
			if len(res.Todo) > 0 {
				batch = append(batch, newEvent(store.Event{
					Type: "todo", Dir: "in", Items: res.Todo,
				}))
			}
			// 读凭据写在工具结果之前：顺序就是模型造成事情的顺序（同 cmd/msg）。
			for _, read := range res.Reads {
				ref := execReadRef(read)
				if ref.Call == "" {
					// read 工具那条路没有 call 参数；调用方在这里知道 id，补上。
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

		// 步数用完时把整轮用量挂在最后一条事件上：和 cmd/msg 一样，一轮的
		// 账集中在一处，Summarize 不会把一个中间步误算成一轮。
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

// execHistory 只回放 user/assistant 的文本消息。
//
// 不把会话里已经落下的 tool 事件拼回协议消息：那需要同一轮的 assistant
// tool_calls，而会话保存的是结果、不是完整协议形状。把 tool_call_id 配错
// 比不配更坏——模型会把结果当成另一次调用的输出。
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
			// 带工具调用的 assistant 不是「一段文本回答」，单独重放会变成
			// 一次没有结果的工具调用。
			if len(event.ToolCalls) > 0 || strings.TrimSpace(event.Content) == "" {
				continue
			}
			out = append(out, modelserver.Message{Role: "assistant", Text: event.Content})
		}
	}
	return out
}

// execTools 把 agent 的工具定义转成 modelserver 的跨进程形状。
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

// storeToolCalls 把一次回应里的工具调用落进会话事件。
func storeToolCalls(calls []modelserver.ToolCall) []store.ToolCall {
	out := make([]store.ToolCall, 0, len(calls))
	for _, call := range calls {
		out = append(out, store.ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments})
	}
	return out
}

// execReadRef 把 FS manager 的读凭据映射成会话事件。两个类型刻意同形，
// 映射只在这一处做——store 不 import filesystem。
func execReadRef(read filesystem.Read) store.ReadRef {
	return store.ReadRef{
		Path: read.Path, Digest: read.Digest, Bytes: read.Bytes, Lines: read.Lines,
		Offset: read.Offset, Limit: read.Limit, Via: read.Via, Call: read.Call, Dir: read.Dir,
	}
}

// firstNonEmpty 取第一个不是空串的值。
func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
