package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"reassay/executor"
	"reassay/localtoken"
	"reassay/modelserver"
	"reassay/store"
)

type sendFailer func(int, error, string)

type sendSelection struct {
	session   *store.Session
	bound     *boundConfiguration
	configRef *modelserver.ConfigurationRef
	provider  string
	model     string
	prompt    string
	steps     int
}

func (s *Server) handleSessionSend(w http.ResponseWriter, r *http.Request) {
	if !localtoken.Check(r, s.token) {
		writeError(w, http.StatusUnauthorized, "Authorization: Bearer <token> is required; the token is in .reassay/token")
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
	selection, ok := s.prepareSend(w, r, span, id, fail)
	if !ok {
		return
	}
	capabilityValue, err := s.executor.Capability(selection.session.ID())
	if err != nil {
		fail(http.StatusInternalServerError, err, err.Error())
		return
	}
	capability := newCapabilityOps(selection.session.ID(), capabilityValue, s.executor.Execute)
	start := time.Now()
	beforeHead, _ := s.chain.Head()
	newEvent := s.eventMaker(ctx, selection.session)
	if !s.appendSendPrompt(selection.session, selection.prompt, newEvent, fail) {
		return
	}
	tree := &subagentTree{remaining: maxChildren}
	result, failure := s.runSession(ctx, selection, capability, tree, newEvent)
	if failure != nil {
		fail(failure.Status, failure.Err, failure.Message)
		return
	}
	span.SetStatus(codes.Ok, "")
	s.writeSendResponse(w, ctx, selection, result, start, beforeHead, capability)
}

func (s *Server) prepareSend(w http.ResponseWriter, r *http.Request, span trace.Span, id string, fail sendFailer) (*sendSelection, bool) {
	req, ok := readSendRequest(r, fail)
	if !ok {
		return nil, false
	}
	session, ok := s.loadSendSession(id, fail)
	if !ok {
		return nil, false
	}
	bound, ok := s.resolveConfiguration(w, req.Configuration)
	if !ok {
		span.SetStatus(codes.Error, "failed to parse configuration")
		return nil, false
	}
	provider, model, ok := s.resolveSendProviderModel(req, bound, fail)
	if !ok {
		return nil, false
	}
	span.SetAttributes(sessionAttributes(id, provider, model)...)
	return &sendSelection{
		session: session, bound: bound, configRef: configurationRef(bound),
		provider: provider, model: model, prompt: req.Prompt, steps: sendSteps(req, bound),
	}, true
}

func readSendRequest(r *http.Request, fail sendFailer) (sendRequest, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		fail(http.StatusBadRequest, err, "failed to read request body: "+err.Error())
		return sendRequest{}, false
	}
	var req sendRequest
	if err := json.Unmarshal(body, &req); err != nil {
		fail(http.StatusBadRequest, err, "request body is not valid JSON: "+err.Error())
		return sendRequest{}, false
	}
	return req, true
}

func (s *Server) loadSendSession(id string, fail sendFailer) (*store.Session, bool) {
	session, err := s.store.Load(id)
	if err != nil {
		fail(http.StatusNotFound, err, "no such session: "+id)
		return nil, false
	}
	if session.Killed() {
		fail(http.StatusConflict, nil, "session has already been terminated")
		return nil, false
	}
	if s.model == nil {
		fail(http.StatusServiceUnavailable, nil,
			"modelserver is not configured: start modelserver, then point to it with -model http://127.0.0.1:8790 (token via -model-token-file or $REASSAY_MODEL_TOKEN). Without it you can only derive context, not execute.")
		return nil, false
	}
	return session, true
}

func (s *Server) resolveSendProviderModel(req sendRequest, bound *boundConfiguration, fail sendFailer) (string, string, bool) {
	provider := firstNonEmpty(strings.TrimSpace(req.Provider), s.modelProvider)
	model := firstNonEmpty(strings.TrimSpace(req.Model), s.modelModel)
	if bound != nil {
		if value := strings.TrimSpace(bound.Revision.Provider); value != "" {
			if provider != "" && provider != value {
				fail(http.StatusBadRequest, nil, "provider conflicts with configuration: request "+provider+", configuration "+value)
				return "", "", false
			}
			provider = value
		}
		if value := strings.TrimSpace(bound.Revision.Model); value != "" {
			if model != "" && model != value {
				fail(http.StatusBadRequest, nil, "model conflicts with configuration: request "+model+", configuration "+value)
				return "", "", false
			}
			model = value
		}
	}
	if provider == "" || model == "" {
		fail(http.StatusBadRequest, nil, "missing provider/model: supply it in the request, or pass defaults to mcpserver with -provider / -model-name")
		return "", "", false
	}
	return provider, model, true
}

func sendSteps(req sendRequest, bound *boundConfiguration) int {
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
	return steps
}

func (s *Server) appendSendPrompt(session *store.Session, prompt string, newEvent func(store.Event) store.Event, fail sendFailer) bool {
	if strings.TrimSpace(prompt) == "" {
		return true
	}
	event := newEvent(store.Event{Type: "message", Dir: "out", Role: "user", Content: prompt})
	if err := session.Append(event); err != nil {
		if errors.Is(err, store.ErrKilled) {
			fail(http.StatusConflict, err, "session has already been terminated")
		} else {
			fail(http.StatusInternalServerError, err, "prompt was not written to the session: "+err.Error())
		}
		return false
	}
	return true
}

func configurationRef(bound *boundConfiguration) *modelserver.ConfigurationRef {
	if bound == nil {
		return nil
	}
	return &modelserver.ConfigurationRef{ID: bound.ID, Revision: bound.Revision.Revision, Digest: bound.Digest}
}

func (s *Server) writeSendResponse(w http.ResponseWriter, ctx context.Context, selection *sendSelection, result runResult, start time.Time, beforeHead int64, capability *capabilityOps) {
	records := 0
	if afterHead, err := s.chain.Head(); err == nil && afterHead > beforeHead {
		records = int(afterHead - beforeHead)
	}
	tps, totalTps := throughput(result.Usage.Output,
		time.Duration(result.Ms)*time.Millisecond, time.Duration(result.TTFT)*time.Millisecond)
	tools := toolNames(s.execTools(selection.bound, capability, selection.session.Header.Depth))
	binding := configurationBinding(selection.bound, tools)
	writeJSON(w, http.StatusOK, sendResponse{
		Session: selection.session.ID(), Text: result.Text, Steps: result.Steps, Stopped: result.Stopped,
		Records: records, Reads: result.Reads, Executions: result.Executions,
		Usage: result.Usage, Tps: tps, TotalTps: totalTps, Children: result.Children,
		Ms: int(time.Since(start).Milliseconds()), Capability: capability.Digest(),
		Configuration: binding, ContextDigest: result.ContextDigest,
	})
}

func throughput(output int, elapsed, ttft time.Duration) (float64, float64) {
	if output <= 0 || elapsed <= 0 {
		return 0, 0
	}
	totalTps := float64(output) / elapsed.Seconds()
	genElapsed := elapsed - ttft
	if genElapsed <= 0 {
		return totalTps, totalTps
	}
	return float64(output) / genElapsed.Seconds(), totalTps
}
