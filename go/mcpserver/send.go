package mcpserver

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.opentelemetry.io/otel/codes"

	"reassay/compaction"
	"reassay/configuration"
	"reassay/executor"
	"reassay/localtoken"
	"reassay/modelserver"
	"reassay/persona"
	"reassay/pricing"
	"reassay/store"
	"reassay/subagent"
	"reassay/telemetry"
)

const (
	defaultExecMax = 8
	hardExecMax    = 32
	maxChildren    = 4
	maxChildSteps  = 12
)

type sendConfiguration struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
	Digest   string `json:"digest,omitempty"`
}

type sendRequest struct {
	Prompt        string             `json:"prompt,omitempty"`
	Provider      string             `json:"provider,omitempty"`
	Model         string             `json:"model,omitempty"`
	MaxSteps      int                `json:"max_steps,omitempty"`
	Configuration *sendConfiguration `json:"configuration,omitempty"`
}

type execution struct {
	Call      string           `json:"call"`
	Tool      string           `json:"tool"`
	Exit      int              `json:"exit"`
	FsSeq     int64            `json:"fs_seq,omitempty"`
	Output    string           `json:"output,omitempty"`
	Denied    bool             `json:"denied"`
	Operation *store.Operation `json:"operation,omitempty"`
}

type sendUsage struct {
	Input      int `json:"input"`
	Cached     int `json:"cached,omitempty"`
	CacheWrite int `json:"cache_write,omitempty"`
	Output     int `json:"output"`
	Reasoning  int `json:"reasoning,omitempty"`
}

type sendResponse struct {
	Session       string                    `json:"session"`
	Text          string                    `json:"text"`
	Steps         int                       `json:"steps"`
	Stopped       string                    `json:"stopped"`
	Records       int                       `json:"records"`
	Reads         int                       `json:"reads"`
	Executions    []execution               `json:"executions"`
	Usage         sendUsage                 `json:"usage"`
	Tps           float64                   `json:"tps"`
	TotalTps      float64                   `json:"total_tps"`
	Price         pricing.Quote             `json:"price"`
	Children      []string                  `json:"children,omitempty"`
	Ms            int                       `json:"ms"`
	Capability    string                    `json:"capability,omitempty"`
	Configuration *sendConfigurationBinding `json:"configuration,omitempty"`
	ContextDigest string                    `json:"context_digest,omitempty"`
}

type sendConfigurationBinding struct {
	ID              string   `json:"id"`
	Revision        int64    `json:"revision"`
	Digest          string   `json:"digest,omitempty"`
	PersonaID       string   `json:"persona_id,omitempty"`
	PersonaRevision int64    `json:"persona_revision,omitempty"`
	PersonaDigest   string   `json:"persona_digest,omitempty"`
	Tools           []string `json:"tools,omitempty"`
}

type boundConfiguration struct {
	ID              string
	Revision        configuration.Revision
	Digest          string
	MaxSteps        int
	MaxTokens       int
	Temperature     *float64
	PersonaID       string
	PersonaRevision int64
	PersonaDigest   string
	Prompt          string
	Instructions    []string
	Skills          []persona.ResolvedSkill
	ToolIDs         map[string]bool
	RestrictTools   bool
}

func (s *Server) resolveConfiguration(w http.ResponseWriter, ref *sendConfiguration) (*boundConfiguration, bool) {
	if ref == nil {
		return nil, true
	}
	if err := s.reloadPersonas(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return nil, false
	}
	if s.configurations == nil {
		writeError(w, http.StatusNotFound, "configuration 未启用：启动 mcpserver 时用 -configurations 指过去")
		return nil, false
	}
	if strings.TrimSpace(ref.ID) == "" {
		writeError(w, http.StatusNotFound, "缺 configuration id")
		return nil, false
	}
	if err := s.configurations.Reload(); err != nil {
		writeError(w, http.StatusInternalServerError, "重新加载配置库失败："+err.Error())
		return nil, false
	}
	var (
		revision configuration.Revision
		err      error
	)
	if ref.Revision <= 0 {
		_, revision, err = s.configurations.Get(ref.ID)
	} else {
		revision, err = s.configurations.Revision(ref.ID, ref.Revision)
	}
	if err != nil {
		if errors.Is(err, configuration.ErrNotFound) {
			writeError(w, http.StatusNotFound, "没有这个配置版本："+err.Error())
			return nil, false
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return nil, false
	}
	digest, err := configuration.Digest(revision)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return nil, false
	}
	if ref.Digest != "" && ref.Digest != digest {
		writeError(w, http.StatusConflict, "configuration digest 不一致：请求 "+ref.Digest+"，实际 "+digest)
		return nil, false
	}
	bound := &boundConfiguration{ID: ref.ID, Revision: revision, Digest: digest}
	if revision.Budget.MaxSteps > 0 {
		bound.MaxSteps = int(revision.Budget.MaxSteps)
	}
	if revision.Params.MaxOutput > 0 {
		bound.MaxTokens = int(revision.Params.MaxOutput)
	}
	if revision.Params.Temperature > 0 {
		temperature := revision.Params.Temperature
		bound.Temperature = &temperature
	}
	if err := s.bindConfiguration(bound); err != nil {
		writeError(w, http.StatusBadRequest, "configuration 解析失败："+err.Error())
		return nil, false
	}
	return bound, true
}

func (s *Server) bindConfiguration(bound *boundConfiguration) error {
	known, err := s.knownTools()
	if err != nil {
		return err
	}
	personaID := strings.TrimSpace(bound.Revision.Persona)
	var personaRevision int64
	skillRefs := make([]persona.SkillRef, 0)
	toolRefs := make([]string, 0)
	personaComponents := 0
	for _, component := range bound.Revision.Components {
		switch component.Kind {
		case "persona":
			personaComponents++
			if personaComponents > 1 {
				return errors.New("configuration 只能有一个 kind=persona 组件")
			}
			id := strings.TrimSpace(component.ID)
			if id == "" {
				return errors.New("persona 组件缺 id")
			}
			revision, err := componentRevision(component.Version)
			if err != nil {
				return err
			}
			if personaID != "" && personaID != id {
				return fmt.Errorf("人格冲突：配置写的是 %q，组件写的是 %q", personaID, id)
			}
			personaID = id
			personaRevision = revision
		case "skill":
			revision, err := componentRevision(component.Version)
			if err != nil {
				return err
			}
			id := strings.TrimSpace(component.ID)
			if id == "" {
				return errors.New("skill 组件缺 id")
			}
			skillRefs = append(skillRefs, persona.SkillRef{ID: id, Revision: revision})
		case "tool":
			toolRefs = append(toolRefs, strings.TrimSpace(component.ID))
		}
	}
	if s.personas == nil {
		return errors.New("人格库未打开")
	}
	if personaID != "" {
		resolved, err := s.personas.Resolve(personaID, personaRevision, skillRefs)
		if err != nil {
			return err
		}
		bound.PersonaID = resolved.PersonaID
		bound.PersonaRevision = resolved.PersonaRevision
		bound.PersonaDigest = resolved.Digest
		bound.Prompt = resolved.Prompt
		bound.Instructions = append([]string(nil), resolved.Instructions...)
		bound.Skills = append([]persona.ResolvedSkill(nil), resolved.Skills...)
		bound.ToolIDs = make(map[string]bool, len(resolved.Tools))
		for _, name := range resolved.Tools {
			if !known[name] {
				return fmt.Errorf("人格 %q 引用了不存在的工具 %q", personaID, name)
			}
			bound.ToolIDs[name] = true
		}
		bound.RestrictTools = true
		for _, name := range toolRefs {
			if !bound.ToolIDs[name] {
				return fmt.Errorf("工具 %q 不在人格 %q 授予的范围内", name, personaID)
			}
		}
		return nil
	}
	if len(skillRefs) == 0 && len(toolRefs) == 0 {
		return nil
	}
	bound.RestrictTools = true
	bound.ToolIDs = make(map[string]bool)
	for _, ref := range skillRefs {
		skill, err := s.personas.Skill(ref.ID, ref.Revision)
		if err != nil {
			return err
		}
		bound.Skills = append(bound.Skills, persona.ResolvedSkill{
			ID: skill.ID, Revision: skill.Revision,
			Instructions: skill.Instructions, Tools: append([]string(nil), skill.Tools...),
		})
		bound.Instructions = append(bound.Instructions, skill.Instructions)
		for _, name := range skill.Tools {
			if !known[name] {
				return fmt.Errorf("技能 %q 引用了不存在的工具 %q", skill.ID, name)
			}
			bound.ToolIDs[name] = true
		}
	}
	for _, name := range toolRefs {
		if name == "" {
			return errors.New("tool 组件缺 id")
		}
		if !known[name] {
			return fmt.Errorf("没有这个工具：%q", name)
		}
		bound.ToolIDs[name] = true
	}
	return nil
}

func componentRevision(version string) (int64, error) {
	value := strings.TrimSpace(version)
	if value == "" {
		return 0, nil
	}
	revision, err := strconv.ParseInt(value, 10, 64)
	if err != nil || revision < 0 {
		return 0, fmt.Errorf("组件版本 %q 不是非负整数", version)
	}
	return revision, nil
}

func (s *Server) reloadPersonas() error {
	if s.personas == nil {
		return nil
	}
	if err := s.personas.Reload(); err != nil {
		return fmt.Errorf("mcpserver: 重新加载人格库失败：%w", err)
	}
	return nil
}

func (s *Server) knownTools() (map[string]bool, error) {
	tools := s.executor.Tools()
	known := make(map[string]bool, len(tools)+1)
	for _, tool := range tools {
		known[tool.Name] = true
	}
	known["subagent"] = true
	return known, nil
}

func (s *Server) handleSessionSend(w http.ResponseWriter, r *http.Request) {
	if !localtoken.Check(r, s.token) {
		writeError(w, http.StatusUnauthorized, "要带 Authorization: Bearer <token>；令牌在 .reassay/token")
		return
	}
	id := r.PathValue("id")
	ctx, span := s.startSession(r.Context(), "send", id, "", "")
	defer span.End()
	fail := func(status int, failure error, message string) {
		if failure != nil {
			span.RecordError(failure)
		}
		span.SetStatus(codes.Error, message)
		writeError(w, status, message)
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		fail(http.StatusBadRequest, err, "读请求体失败："+err.Error())
		return
	}
	var req sendRequest
	if err := json.Unmarshal(body, &req); err != nil {
		fail(http.StatusBadRequest, err, "请求体不是合法 JSON："+err.Error())
		return
	}
	session, err := s.store.Load(id)
	if err != nil {
		fail(http.StatusNotFound, err, "没有这个会话："+id)
		return
	}
	if session.Killed() {
		fail(http.StatusConflict, nil, "会话已经终止")
		return
	}
	if s.model == nil {
		fail(http.StatusServiceUnavailable, nil,
			"没有配置 modelserver：先启动 modelserver，再用 -model http://127.0.0.1:8790 指过来（令牌走 -model-token-file 或 $REASSAY_MODEL_TOKEN）。不配置就只能推导上下文，不能执行。")
		return
	}

	bound, ok := s.resolveConfiguration(w, req.Configuration)
	if !ok {
		span.SetStatus(codes.Error, "configuration 解析失败")
		return
	}

	provider := firstNonEmpty(strings.TrimSpace(req.Provider), s.modelProvider)
	model := firstNonEmpty(strings.TrimSpace(req.Model), s.modelModel)
	if bound != nil {
		if value := strings.TrimSpace(bound.Revision.Provider); value != "" {
			if provider != "" && provider != value {
				fail(http.StatusBadRequest, nil, "provider 与 configuration 不一致：请求 "+provider+"，配置 "+value)
				return
			}
			provider = value
		}
		if value := strings.TrimSpace(bound.Revision.Model); value != "" {
			if model != "" && model != value {
				fail(http.StatusBadRequest, nil, "model 与 configuration 不一致：请求 "+model+"，配置 "+value)
				return
			}
			model = value
		}
	}
	if provider == "" || model == "" {
		fail(http.StatusBadRequest, nil, "缺 provider/model：请求里给，或启动 mcpserver 时用 -provider / -model-name 给默认值")
		return
	}
	span.SetAttributes(sessionAttributes(id, provider, model)...)
	steps := req.MaxSteps
	if steps <= 0 {
		if bound != nil && bound.MaxSteps > 0 {
			steps = bound.MaxSteps
		} else {
			steps = defaultExecMax
		}
	}
	if steps < 1 {
		steps = 1
	}
	if steps > hardExecMax {
		steps = hardExecMax
	}

	capabilityValue, err := s.executor.Capability(session.ID())
	if err != nil {
		fail(http.StatusInternalServerError, err, err.Error())
		return
	}
	capability := newCapabilityOps(session.ID(), capabilityValue, s.executor.Execute, subagent.Attenuate)

	var configRef *modelserver.ConfigurationRef
	if bound != nil {
		configRef = configurationRef(bound.ID, bound.Revision.Revision, bound.Digest)
	}

	start := time.Now()
	beforeHead, _ := s.chain.Head()
	newEvent := s.eventMaker(ctx, session)
	if strings.TrimSpace(req.Prompt) != "" {
		event := newEvent(store.Event{Type: "message", Dir: "out", Role: "user", Content: req.Prompt})
		if err := session.Append(event); err != nil {
			if errors.Is(err, store.ErrKilled) {
				fail(http.StatusConflict, err, "会话已经终止")
				return
			}
			fail(http.StatusInternalServerError, err, "提问没写进会话："+err.Error())
			return
		}
	}

	tree := &subagentTree{remaining: maxChildren}
	result, failure := s.runSession(ctx, session, provider, model, steps, bound, configRef, capability, tree)
	if failure != nil {
		fail(failure.Status, failure.Err, failure.Message)
		return
	}
	elapsed := time.Since(start)
	records := 0
	if afterHead, err := s.chain.Head(); err == nil && afterHead > beforeHead {
		records = int(afterHead - beforeHead)
	}
	tps, totalTps := pricing.Throughput(result.Usage.Output,
		time.Duration(result.Ms)*time.Millisecond, time.Duration(result.TTFT)*time.Millisecond)
	quote := pricing.QuoteFor(provider, model, pricing.Tokens{
		Input: result.Usage.Input, CacheRead: result.Usage.Cached,
		CacheWrite: result.Usage.CacheWrite, Output: result.Usage.Output,
		Reasoning: result.Usage.Reasoning,
	})
	span.SetStatus(codes.Ok, "")
	binding := configurationBinding(bound, toolNames(s.execTools(bound, capability, session.Header.Depth)))
	writeJSON(w, http.StatusOK, sendResponse{
		Session: session.ID(), Text: result.Text, Steps: result.Steps, Stopped: result.Stopped,
		Records: records, Reads: result.Reads, Executions: result.Executions,
		Usage: result.Usage, Tps: tps, TotalTps: totalTps, Price: quote,
		Children: result.Children, Ms: int(elapsed.Milliseconds()),
		Capability: capability.Digest(), Configuration: binding, ContextDigest: result.ContextDigest,
	})
}

type runResult struct {
	Text          string
	Steps         int
	Stopped       string
	Executions    []execution
	Reads         int
	Usage         sendUsage
	Cost          float64
	Priced        bool
	TTFT          int
	Ms            int
	Children      []string
	ContextDigest string
}

type runFailure struct {
	Status  int
	Err     error
	Message string
}

func (s *Server) runSession(
	ctx context.Context, session *store.Session, provider, model string, steps int,
	bound *boundConfiguration, configRef *modelserver.ConfigurationRef,
	capability *capabilityOps, tree *subagentTree,
) (runResult, *runFailure) {
	messages := execHistory(session)
	tools := s.execTools(bound, capability, session.Header.Depth)
	toolList := toolNames(tools)
	newEvent := s.eventMaker(ctx, session)
	var (
		result     runResult
		usage      sendUsage
		text       string
		stopped    string
		modelTTFT  int
		modelMs    int
		cost       float64
		priced     = true
		executions = make([]execution, 0)
		readsCount int
		children   []string
	)
	for round := 0; round < steps; round++ {
		context, err := s.DeriveWith(session, 0, boundPrefix(bound))
		if err != nil {
			return result, &runFailure{Status: http.StatusInternalServerError, Err: err, Message: err.Error()}
		}
		contextHash := digestContext(context.Text)
		result.ContextDigest = contextHash

		contextEvent := newEvent(store.Event{
			Type: "context", Dir: "out",
			Configuration:         configurationID(bound),
			ConfigurationRevision: configurationRevision(bound),
			ConfigurationDigest:   configurationDigest(bound),
			ContextDigest:         contextHash,
			Persona:               boundPersonaID(bound),
			PersonaRevision:       boundPersonaRevision(bound),
			PersonaDigest:         boundPersonaDigest(bound),
			Tools:                 toolList,
		})
		if err := session.Append(contextEvent); err != nil {
			return result, appendFailure(err)
		}

		request := modelserver.ChatRequest{
			ID:            modelserver.NewRequestID(),
			Provider:      provider,
			Model:         model,
			System:        context.Text,
			Messages:      messages,
			Tools:         tools,
			Configuration: configRef,
			ContextDigest: contextHash,
		}
		if bound != nil {
			request.MaxTokens = bound.MaxTokens
			request.Temperature = bound.Temperature
		}
		reply, err := s.model.Chat(ctx, request)
		if err != nil {
			return result, &runFailure{Status: http.StatusBadGateway, Err: err, Message: "模型调用失败：" + err.Error()}
		}
		usage.Input += reply.Usage.Input
		usage.Cached += reply.Usage.CacheRead
		usage.CacheWrite += reply.Usage.CacheWrite
		usage.Output += reply.Usage.Output
		usage.Reasoning += reply.Usage.Reasoning
		modelTTFT += reply.TTFTMs
		modelMs += reply.Ms
		if strings.TrimSpace(reply.Text) != "" {
			text = reply.Text
		}
		replyQuote := pricing.QuoteFor(provider, model, pricing.Tokens{
			Input: reply.Usage.Input, CacheRead: reply.Usage.CacheRead,
			CacheWrite: reply.Usage.CacheWrite, Output: reply.Usage.Output,
			Reasoning: reply.Usage.Reasoning,
		})
		cost += replyQuote.TotalUSD
		priced = priced && replyQuote.Priced
		result.Steps++

		if len(reply.ToolCalls) == 0 {
			event := newEvent(store.Event{
				Type: "message", Dir: "in", Role: "assistant", Content: reply.Text,
				Ms: modelMs, TTFTMs: modelTTFT,
				Input: usage.Input, Cached: usage.Cached,
				CacheWrite: usage.CacheWrite, Output: usage.Output,
				Reasoning: usage.Reasoning, CostUSD: cost, PriceVersion: pricing.TableVersion,
				Priced: &priced,
			})
			if err := session.Append(event); err != nil {
				return result, appendFailure(err)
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
			if call.Name == "subagent" {
				outcome := s.runSubagent(ctx, session, provider, model, steps, bound, capability, tree, call, newEvent)
				usage.Input += outcome.Usage.Input
				usage.Cached += outcome.Usage.Cached
				usage.CacheWrite += outcome.Usage.CacheWrite
				usage.Output += outcome.Usage.Output
				usage.Reasoning += outcome.Usage.Reasoning
				cost += outcome.Cost
				priced = priced && outcome.Priced
				modelMs += outcome.ModelMs
				modelTTFT += outcome.ModelTTFT
				readsCount += outcome.Reads
				children = append(children, outcome.Children...)
				if outcome.Spawn != nil {
					batch = append(batch, *outcome.Spawn)
				}
				if outcome.Result != nil {
					batch = append(batch, *outcome.Result)
				}
				toolEvent := store.Event{
					Type: "message", Dir: "out", Role: "tool",
					Content: outcome.Text, ToolCallID: call.ID,
				}
				batch = append(batch, newEvent(toolEvent))
				executions = append(executions, execution{
					Call: call.ID, Tool: call.Name, Exit: outcome.Exit, Output: outcome.Text,
				})
				messages = append(messages, modelserver.Message{
					Role: "tool", ToolCallID: call.ID, Text: outcome.Text,
				})
				continue
			}
			toolCall := executor.Call{ID: call.ID, Name: call.Name, Arguments: call.Arguments}
			op, res := capability.Execute(ctx, toolCall)

			if len(res.Todo) > 0 {
				batch = append(batch, newEvent(store.Event{
					Type: "todo", Dir: "in", Items: res.Todo,
				}))
			}
			for _, read := range res.Reads {
				ref := store.ReadRef{
					Path: read.Path, Digest: read.Digest, Bytes: read.Bytes, Lines: read.Lines,
					Offset: read.Offset, Limit: read.Limit, Via: read.Via, Call: read.Call, Dir: read.Dir,
				}
				if ref.Call == "" {
					ref.Call = call.ID
				}
				batch = append(batch, newEvent(store.Event{
					Type: "read", Dir: "out", Read: &ref,
				}))
				readsCount++
			}

			modelText := executor.FormatResult(res)
			toolEvent := store.Event{
				Type: "message", Dir: "out", Role: "tool",
				Content: modelText, ToolCallID: call.ID,
				FsSeq: res.Seq, FsChanged: res.Changed, FsGroup: res.Group,
				Operation: storeOperation(op),
			}
			if op.TraceID != "" {
				toolEvent.TraceID, toolEvent.SpanID = op.TraceID, op.SpanID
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
				Denied: op.Denied, Operation: storeOperation(op),
			})
			messages = append(messages, modelserver.Message{
				Role: "tool", ToolCallID: call.ID, Text: modelText,
			})
		}

		if round == steps-1 {
			last := &batch[0]
			last.Ms = modelMs
			last.TTFTMs = modelTTFT
			last.Input = usage.Input
			last.Cached = usage.Cached
			last.CacheWrite = usage.CacheWrite
			last.Output = usage.Output
			last.Reasoning = usage.Reasoning
			last.CostUSD = cost
			last.PriceVersion = pricing.TableVersion
			last.Priced = &priced
		}
		if err := session.Append(batch...); err != nil {
			return result, appendFailure(err)
		}
	}

	if stopped == "" {
		stopped = "max_steps"
	}
	result.Text = text
	result.Stopped = stopped
	result.Executions = executions
	result.Reads = readsCount
	result.Usage = usage
	result.Cost = cost
	result.Priced = priced
	result.TTFT = modelTTFT
	result.Ms = modelMs
	result.Children = children
	return result, nil
}

func appendFailure(err error) *runFailure {
	if errors.Is(err, store.ErrKilled) {
		return &runFailure{Status: http.StatusConflict, Err: err, Message: "会话已经终止"}
	}
	return &runFailure{Status: http.StatusInternalServerError, Err: err, Message: "写进会话失败：" + err.Error()}
}

func (s *Server) eventMaker(ctx context.Context, session *store.Session) func(store.Event) store.Event {
	lastID := store.LastID(session.Events)
	return func(event store.Event) store.Event {
		event.ID = store.NewID()
		event.Parent = lastID
		if event.Time == 0 {
			event.Time = s.now().UnixMilli()
		}
		if event.TraceID == "" {
			event.TraceID, event.SpanID = telemetry.TraceIDs(ctx)
		}
		lastID = event.ID
		return event
	}
}

type subagentTree struct {
	remaining int
}

type subagentArgs struct {
	Prompt   string `json:"prompt"`
	Persona  string `json:"persona"`
	MaxSteps int    `json:"max_steps"`
}

type subagentOutcome struct {
	Text      string
	Exit      int
	Spawn     *store.Event
	Result    *store.Event
	Usage     sendUsage
	Cost      float64
	Priced    bool
	ModelMs   int
	ModelTTFT int
	Reads     int
	Children  []string
}

func (s *Server) runSubagent(
	ctx context.Context, parent *store.Session, provider, model string, parentSteps int,
	bound *boundConfiguration, capability *capabilityOps, tree *subagentTree,
	call modelserver.ToolCall, newEvent func(store.Event) store.Event,
) subagentOutcome {
	fail := func(message string) subagentOutcome {
		return subagentOutcome{Text: message, Exit: 1}
	}
	var args subagentArgs
	if strings.TrimSpace(call.Arguments) != "" {
		if err := json.Unmarshal([]byte(call.Arguments), &args); err != nil {
			return fail("子代理参数不是合法 JSON：" + err.Error())
		}
	}
	args.Prompt = strings.TrimSpace(args.Prompt)
	if args.Prompt == "" {
		return fail("子代理缺 prompt")
	}
	if tree.remaining <= 0 {
		return fail(fmt.Sprintf("这次 send 最多派生 %d 个子代理", maxChildren))
	}
	if capability == nil || !capability.Delegate() {
		return fail("当前能力不能派生代理")
	}
	if err := subagent.CheckDepth(parent.Header.Depth, subagent.DefaultMaxDepth); err != nil {
		return fail(err.Error())
	}
	childBound := bound
	personaID := strings.TrimSpace(args.Persona)
	if personaID != "" {
		if s.personas == nil {
			return fail("人格库未打开")
		}
		if err := s.reloadPersonas(); err != nil {
			return fail(err.Error())
		}
		resolved, err := s.personas.Resolve(personaID, 0, nil)
		if err != nil {
			return fail("没有这个人格：" + err.Error())
		}
		if bound != nil && bound.RestrictTools {
			for _, name := range resolved.Tools {
				if !bound.ToolIDs[name] {
					return fail(fmt.Sprintf("子代理人格 %q 的工具 %q 超出父代理范围", personaID, name))
				}
			}
		}
		childBound = &boundConfiguration{
			ID: configurationID(bound), Digest: configurationDigest(bound),
			PersonaID: resolved.PersonaID, PersonaRevision: resolved.PersonaRevision,
			PersonaDigest: resolved.Digest, Prompt: resolved.Prompt,
			Instructions: append([]string(nil), resolved.Instructions...),
			Skills:       append([]persona.ResolvedSkill(nil), resolved.Skills...),
			ToolIDs:      make(map[string]bool), RestrictTools: true,
		}
		if bound != nil {
			childBound.Revision = bound.Revision
			childBound.MaxSteps = bound.MaxSteps
			childBound.MaxTokens = bound.MaxTokens
			childBound.Temperature = bound.Temperature
		}
		for _, name := range resolved.Tools {
			childBound.ToolIDs[name] = true
		}
	}
	childSteps := parentSteps
	if childSteps > maxChildSteps {
		childSteps = maxChildSteps
	}
	if args.MaxSteps > 0 && args.MaxSteps < childSteps {
		childSteps = args.MaxSteps
	}
	if childSteps < 1 {
		childSteps = 1
	}
	depth := parent.Header.Depth + 1
	delegate := depth < subagent.DefaultMaxDepth
	child, err := s.store.CreateChild(parent.Header.Cwd, provider, model, parent.ID(), depth)
	if err != nil {
		return fail("建子会话失败：" + err.Error())
	}
	childCapability, err := capability.Attenuate(child.ID(), delegate)
	if err != nil {
		return fail("子代理能力衰减失败：" + err.Error())
	}
	tree.remaining--
	childEvent := s.eventMaker(ctx, child)
	promptEvent := childEvent(store.Event{Type: "message", Dir: "out", Role: "user", Content: args.Prompt})
	if err := child.Append(promptEvent); err != nil {
		return fail("子代理提问没写进会话：" + err.Error())
	}
	spawn := newEvent(store.Event{
		Type: "spawn", Dir: "out", Child: child.ID(), Depth: depth,
		Persona: personaID, Capability: childCapability.Digest(), Content: args.Prompt,
	})
	outcome := subagentOutcome{Exit: 0, Spawn: &spawn, Children: []string{child.ID()}}
	childResult, failure := s.runSession(ctx, child, provider, model, childSteps, childBound, nil, childCapability, tree)
	if failure != nil {
		outcome.Exit = 1
		outcome.Text = "子代理失败：" + failure.Message
		result := newEvent(store.Event{
			Type: "result", Dir: "in", Child: child.ID(), Content: outcome.Text,
			Warning: failure.Message,
		})
		outcome.Result = &result
		return outcome
	}
	outcome.Usage = childResult.Usage
	outcome.Cost = childResult.Cost
	outcome.Priced = childResult.Priced
	outcome.ModelMs = childResult.Ms
	outcome.ModelTTFT = childResult.TTFT
	outcome.Reads = childResult.Reads
	outcome.Children = append(outcome.Children, childResult.Children...)
	outcome.Text = fmt.Sprintf(
		"子代理 %s（深度 %d）完成。\n%s\n用量：输入 %d，缓存读 %d，缓存写 %d，输出 %d，推理 %d；费用 %.6f USD（%s）。",
		child.ID(), depth, childResult.Text, childResult.Usage.Input, childResult.Usage.Cached,
		childResult.Usage.CacheWrite, childResult.Usage.Output, childResult.Usage.Reasoning,
		childResult.Cost, pricing.TableVersion,
	)
	result := newEvent(store.Event{
		Type: "result", Dir: "in", Child: child.ID(), Content: childResult.Text,
	})
	if childResult.Stopped == "max_steps" {
		result.Warning = "子代理达到步数上限"
	}
	outcome.Result = &result
	return outcome
}

func boundPrefix(bound *boundConfiguration) string {
	if bound == nil {
		return ""
	}
	parts := make([]string, 0, len(bound.Instructions)+1)
	if strings.TrimSpace(bound.Prompt) != "" {
		parts = append(parts, strings.TrimSpace(bound.Prompt))
	}
	for _, instruction := range bound.Instructions {
		if strings.TrimSpace(instruction) != "" {
			parts = append(parts, strings.TrimSpace(instruction))
		}
	}
	return strings.Join(parts, "\n\n")
}

func (s *Server) execTools(bound *boundConfiguration, capability *capabilityOps, depth int) []modelserver.Tool {
	tools := s.executor.Tools()
	out := make([]modelserver.Tool, 0, len(tools)+1)
	for _, tool := range tools {
		if bound != nil && bound.RestrictTools && !bound.ToolIDs[tool.Name] {
			continue
		}
		out = append(out, modelserver.Tool{
			Name: tool.Name, Description: tool.Description, Parameters: tool.Parameters,
		})
	}
	delegate := capability != nil && capability.Delegate() && depth < subagent.DefaultMaxDepth
	allowed := bound == nil || !bound.RestrictTools || bound.ToolIDs["subagent"]
	if delegate && allowed {
		out = append(out, modelserver.Tool{
			Name:        "subagent",
			Description: "派生一个子会话去完成独立任务；子代理不能扩大权限，最多 4 个。",
			Parameters: json.RawMessage(`{"type":"object","properties":{` +
				`"prompt":{"type":"string","description":"交给子代理的任务"},` +
				`"persona":{"type":"string","description":"可选的人格 id"},` +
				`"max_steps":{"type":"integer","description":"子代理最多几步"}},"required":["prompt"]}`),
		})
	}
	return out
}

func storeOperation(op executor.Operation) *store.Operation {
	return &store.Operation{
		ID: op.ID, Kind: op.Kind, Tool: op.Tool, Path: op.Path, Command: op.Command,
		Reversibility: op.Reversibility, Writes: op.Writes,
		NeedsCheckpoint: op.NeedsCheckpoint, Residuals: op.Residuals,
		Reason: op.Reason, Denied: op.Denied,
		TraceID: op.TraceID, SpanID: op.SpanID,
	}
}

func digestContext(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

func configurationID(bound *boundConfiguration) string {
	if bound == nil {
		return ""
	}
	return bound.ID
}

func configurationRevision(bound *boundConfiguration) int64 {
	if bound == nil {
		return 0
	}
	return bound.Revision.Revision
}

func configurationDigest(bound *boundConfiguration) string {
	if bound == nil {
		return ""
	}
	return bound.Digest
}

func boundPersonaID(bound *boundConfiguration) string {
	if bound == nil {
		return ""
	}
	return bound.PersonaID
}

func boundPersonaRevision(bound *boundConfiguration) int64 {
	if bound == nil {
		return 0
	}
	return bound.PersonaRevision
}

func boundPersonaDigest(bound *boundConfiguration) string {
	if bound == nil {
		return ""
	}
	return bound.PersonaDigest
}

func toolNames(tools []modelserver.Tool) []string {
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	return names
}

func configurationRef(id string, revision int64, digest string) *modelserver.ConfigurationRef {
	return &modelserver.ConfigurationRef{ID: id, Revision: revision, Digest: digest}
}

func configurationBinding(bound *boundConfiguration, tools []string) *sendConfigurationBinding {
	if bound == nil {
		return nil
	}
	return &sendConfigurationBinding{
		ID: bound.ID, Revision: bound.Revision.Revision, Digest: bound.Digest,
		PersonaID: bound.PersonaID, PersonaRevision: bound.PersonaRevision,
		PersonaDigest: bound.PersonaDigest, Tools: tools,
	}
}

func execHistory(session *store.Session) []modelserver.Message {
	events := session.Events
	boundary := compaction.Latest(events)
	if boundary.Seq > 0 {
		events = compaction.Tail(events, &boundary)
	}
	out := make([]modelserver.Message, 0, len(events))
	for _, event := range events {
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

func storeToolCalls(calls []modelserver.ToolCall) []store.ToolCall {
	out := make([]store.ToolCall, 0, len(calls))
	for _, call := range calls {
		out = append(out, store.ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments})
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

type capabilityOps struct {
	digest    string
	delegate  bool
	execute   func(context.Context, executor.Call) (executor.Operation, executor.Result)
	attenuate func(string, bool) (*capabilityOps, error)
}

func (c *capabilityOps) Digest() string { return c.digest }

func (c *capabilityOps) Delegate() bool { return c.delegate }

func (c *capabilityOps) Execute(ctx context.Context, call executor.Call) (executor.Operation, executor.Result) {
	return c.execute(ctx, call)
}

func (c *capabilityOps) Attenuate(child string, delegate bool) (*capabilityOps, error) {
	return c.attenuate(child, delegate)
}

func newCapabilityOps[C interface {
	Digest() string
	Delegate() bool
}](
	sessionID string, capability C,
	execute func(context.Context, C, string, executor.Call) (executor.Operation, executor.Result),
	attenuate func(C, string, bool) (C, error),
) *capabilityOps {
	ops := &capabilityOps{
		digest:   capability.Digest(),
		delegate: capability.Delegate(),
		execute: func(ctx context.Context, call executor.Call) (executor.Operation, executor.Result) {
			return execute(ctx, capability, sessionID, call)
		},
	}
	ops.attenuate = func(child string, delegate bool) (*capabilityOps, error) {
		childCapability, err := attenuate(capability, child, delegate)
		if err != nil {
			return nil, err
		}
		return newCapabilityOps(child, childCapability, execute, attenuate), nil
	}
	return ops
}
