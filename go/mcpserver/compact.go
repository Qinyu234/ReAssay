package mcpserver

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"go.opentelemetry.io/otel/codes"

	"reassay/compaction"
	"reassay/localtoken"
	"reassay/modelserver"
	"reassay/pricing"
	"reassay/store"
)

type compactRequest struct {
	KeepLast      *int               `json:"keep_last,omitempty"`
	MaxTokens     int                `json:"max_tokens,omitempty"`
	Configuration *sendConfiguration `json:"configuration,omitempty"`
}

type compactResponse struct {
	Session  string        `json:"session"`
	FromSeq  int64         `json:"from_seq"`
	ToSeq    int64         `json:"to_seq"`
	Summary  string        `json:"summary"`
	Warning  string        `json:"warning,omitempty"`
	Usage    sendUsage     `json:"usage"`
	Tps      float64       `json:"tps"`
	TotalTps float64       `json:"total_tps"`
	Price    pricing.Quote `json:"price"`
	KeepLast int           `json:"keep_last"`
}

const (
	defaultCompactKeepLast = 6
	defaultCompactTokens   = 1200
	hardCompactTokens      = 4096
)

func (s *Server) handleSessionCompact(w http.ResponseWriter, r *http.Request) {
	if !localtoken.Check(r, s.token) {
		writeError(w, http.StatusUnauthorized, "要带 Authorization: Bearer <token>；令牌在 .reassay/token")
		return
	}
	id := r.PathValue("id")
	ctx, span := s.startSession(r.Context(), "compact", id, "", "")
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
	var req compactRequest
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			fail(http.StatusBadRequest, err, "请求体不是合法 JSON："+err.Error())
			return
		}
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
	bound, ok := s.resolveConfiguration(w, req.Configuration)
	if !ok {
		span.SetStatus(codes.Error, "configuration 解析失败")
		return
	}
	keepLast := defaultCompactKeepLast
	if req.KeepLast != nil {
		keepLast = *req.KeepLast
	}
	if keepLast < 0 {
		keepLast = 0
	}
	boundary := compaction.Latest(session.Events)
	var boundaryRef *compaction.Boundary
	if boundary.Seq > 0 {
		boundaryRef = &boundary
	}
	older := compaction.Older(session.Events, boundaryRef, keepLast)
	if len(older) == 0 {
		fail(http.StatusBadRequest, nil, "没有可压缩的历史")
		return
	}
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = defaultCompactTokens
	}
	if maxTokens > hardCompactTokens {
		maxTokens = hardCompactTokens
	}
	finish := func(summary, warning string, usage sendUsage, ttft int, elapsed time.Duration) {
		if strings.TrimSpace(summary) == "" {
			summary = compactFallback(older, boundary)
		}
		quote := pricing.QuoteFor(s.compactProvider(bound), s.compactModel(bound), pricing.Tokens{
			Input: usage.Input, CacheRead: usage.Cached, CacheWrite: usage.CacheWrite,
			Output: usage.Output, Reasoning: usage.Reasoning,
		})
		event := s.eventMaker(ctx, session)(store.Event{
			Type: "compact", Dir: "in", Content: summary,
			Compact: &store.Compact{
				FromSeq: int(older[0].Seq), ToSeq: int(older[len(older)-1].Seq),
				KeepLast: keepLast, Summary: summary,
			},
			Input: usage.Input, Cached: usage.Cached, CacheWrite: usage.CacheWrite,
			Output: usage.Output, Reasoning: usage.Reasoning,
			Ms: int(elapsed.Milliseconds()), TTFTMs: ttft,
			CostUSD: quote.TotalUSD, PriceVersion: pricing.TableVersion, Priced: &quote.Priced,
			Warning: warning,
		})
		if err := session.Append(event); err != nil {
			if errors.Is(err, store.ErrKilled) {
				fail(http.StatusConflict, err, "会话已经终止")
				return
			}
			fail(http.StatusInternalServerError, err, "摘要没写进会话："+err.Error())
			return
		}
		tps, totalTps := pricing.Throughput(usage.Output, elapsed, time.Duration(ttft)*time.Millisecond)
		span.SetStatus(codes.Ok, "")
		writeJSON(w, http.StatusOK, compactResponse{
			Session: session.ID(), FromSeq: older[0].Seq, ToSeq: older[len(older)-1].Seq,
			Summary: summary, Warning: warning, Usage: usage, Tps: tps, TotalTps: totalTps,
			Price: quote, KeepLast: keepLast,
		})
	}
	if s.model == nil {
		finish("", "没有配置 modelserver，改用确定性摘要", sendUsage{}, 0, 0)
		return
	}
	provider := s.compactProvider(bound)
	model := s.compactModel(bound)
	if provider == "" || model == "" {
		fail(http.StatusBadRequest, nil, "缺 provider/model：请求里给，或启动 mcpserver 时用 -provider / -model-name 给默认值")
		return
	}
	start := time.Now()
	reply, chatErr := s.model.Chat(ctx, modelserver.ChatRequest{
		ID:       modelserver.NewRequestID(),
		Provider: provider,
		Model:    model,
		System:   "把下面较早的对话压缩成一段摘要，保留目标、已改文件、读过文件、命令、待办、未完成事项；不要编造。",
		Messages: []modelserver.Message{{
			Role: "user", Text: compactTranscript(older, boundary),
		}},
		MaxTokens: maxTokens,
	})
	elapsed := time.Since(start)
	if chatErr != nil {
		finish("", "模型压缩失败，改用确定性摘要："+chatErr.Error(), sendUsage{}, 0, elapsed)
		return
	}
	usage := sendUsage{
		Input: reply.Usage.Input, Cached: reply.Usage.CacheRead,
		CacheWrite: reply.Usage.CacheWrite, Output: reply.Usage.Output,
		Reasoning: reply.Usage.Reasoning,
	}
	warning := ""
	if strings.TrimSpace(reply.Text) == "" {
		warning = "模型返回空摘要，改用确定性摘要"
	}
	finish(reply.Text, warning, usage, reply.TTFTMs, elapsed)
}

func compactTranscript(older []store.Event, boundary compaction.Boundary) string {
	transcript := compaction.Transcript(older, 24000)
	if summary := strings.TrimSpace(boundary.Summary); summary != "" {
		transcript = "较早对话的摘要：\n" + summary + "\n\n" + transcript
	}
	return transcript
}

func compactFallback(older []store.Event, boundary compaction.Boundary) string {
	summary := compaction.Deterministic(older, 24000)
	if previous := strings.TrimSpace(boundary.Summary); previous != "" {
		summary = "较早对话的摘要：\n" + previous + "\n\n" + summary
	}
	return summary
}

func (s *Server) compactProvider(bound *boundConfiguration) string {
	provider := firstNonEmpty(s.modelProvider)
	if bound != nil {
		provider = firstNonEmpty(strings.TrimSpace(bound.Revision.Provider), provider)
	}
	return provider
}

func (s *Server) compactModel(bound *boundConfiguration) string {
	model := firstNonEmpty(s.modelModel)
	if bound != nil {
		model = firstNonEmpty(strings.TrimSpace(bound.Revision.Model), model)
	}
	return model
}
