package modelserver

import (
	"context"
	"net/http"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"reassay/llm"
)

func (s *Server) runStreamChat(w http.ResponseWriter, ctx context.Context, span trace.Span, req ChatRequest, digest string, pending *flight) {
	writeStreamHeader(w)
	flusher, _ := w.(http.Flusher)
	response, deltas, err := s.call(ctx, req, func(delta string) {
		writeEvent(w, map[string]any{"delta": delta})
		if flusher != nil {
			flusher.Flush()
		}
	})
	if err != nil {
		s.failChat(span, pending, req.ID, err)
		writeEvent(w, map[string]any{"error": err.Error()})
		if flusher != nil {
			flusher.Flush()
		}
		return
	}
	span.SetStatus(codes.Ok, "")
	setChatResponseAttributes(span, response)
	s.publish(req, digest, response, deltas, pending)
	writeEvent(w, map[string]any{"done": true, "response": response})
	if flusher != nil {
		flusher.Flush()
	}
}

func (s *Server) call(ctx context.Context, req ChatRequest, onDelta func(string)) (*ChatResponse, []string, error) {
	release, err := s.takeSeat(ctx, req.Provider)
	if err != nil {
		return nil, nil, err
	}
	defer release()
	client := req.client
	if client == nil {
		client = s.client
	}
	request := llm.Request{
		Provider: req.Provider, Model: req.Model, System: req.System,
		Messages: toLLM(req.Messages), Tools: toLLMTools(req.Tools),
		MaxTokens: req.MaxTokens, Temperature: req.Temperature,
	}
	response, deltas, err := callLLM(ctx, client, request, req.Stream, onDelta)
	if err != nil {
		line := s.usageLine(req, req.Model, 0)
		line.Error = err.Error()
		_ = s.usage.append(line)
		return nil, deltas, chatFailure(err)
	}
	response.ID = req.ID
	response.Configuration = req.binding
	response.ContextDigest = req.ContextDigest
	line := s.usageLine(req, response.Model, response.Ms)
	applyUsage(&line, response)
	if err := s.usage.append(line); err != nil {
		response.Warning = err.Error()
	}
	return response, deltas, nil
}

func callLLM(ctx context.Context, client *llm.Client, request llm.Request, stream bool, onDelta func(string)) (*ChatResponse, []string, error) {
	start := sdkNow()
	var answer *llm.Response
	var err error
	var deltas []string
	if stream {
		answer, err = llm.Stream(ctx, client, request, func(delta string) {
			deltas = append(deltas, delta)
			if onDelta != nil {
				onDelta(delta)
			}
		})
	} else {
		answer, err = llm.Call(ctx, client, request)
	}
	if err != nil {
		return nil, deltas, err
	}
	return &ChatResponse{
		Text: answer.Text, ToolCalls: fromLLMTools(answer.ToolCalls), Model: answer.Model,
		TTFTMs: int(answer.TTFT.Milliseconds()), Ms: int(sdkSince(start).Milliseconds()),
		Usage: Usage{
			Input: answer.Usage.Input, CacheRead: answer.Usage.CacheRead,
			CacheWrite: answer.Usage.CacheWrite, Output: answer.Usage.Output,
			Reasoning: answer.Usage.Reasoning,
		},
	}, deltas, nil
}

func (s *Server) usageLine(req ChatRequest, model string, took int) UsageLine {
	line := UsageLine{At: s.now().UnixMilli(), ID: req.ID, Provider: req.Provider, Model: model, Ms: took}
	if req.binding != nil {
		line.Configuration = req.binding.ID
		line.ConfigurationRevision = req.binding.Revision
		line.ConfigurationDigest = req.binding.Digest
	}
	line.ContextDigest = req.ContextDigest
	return line
}

func applyUsage(line *UsageLine, response *ChatResponse) {
	line.TTFTMs = response.TTFTMs
	line.Input = response.Usage.Input
	line.CacheRead = response.Usage.CacheRead
	line.CacheWrite = response.Usage.CacheWrite
	line.Output = response.Usage.Output
	line.Reasoning = response.Usage.Reasoning
}
