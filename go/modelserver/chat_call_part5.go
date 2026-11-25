package modelserver

import (
	"context"
	"reassay/llm"
)

func _raaefd69cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raaefd69cLoop)
	if !_raaefd69cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raaefd69cLoopMatches(signal _raaefd69cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raaefd69cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raaefd69cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func callLLM(ctx context.Context, client *llm.Client,
	request llm.Request, stream bool, onDelta func(string)) (*ChatResponse, []string, error) {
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
	return &ChatResponse{Text: answer.Text,
		ToolCalls: fromLLMTools(answer.ToolCalls), Model: answer.Model,
		TTFTMs: int(answer.TTFT.Milliseconds()),
		Ms:     int(sdkSince(start).Milliseconds()),
		Usage: Usage{Input: answer.Usage.Input, CacheRead: answer.Usage.CacheRead,
			CacheWrite: answer.Usage.CacheWrite, Output: answer.Usage.Output, Reasoning: answer.Usage.Reasoning}}, deltas, nil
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
