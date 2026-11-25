package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"reassay/llm"
)

func (r *Runner) run(ctx context.Context, req llm.Request, steps, budget int) (*llm.Response, error) {
	var usage llm.Usage
	var ttft time.Duration
	for step := 0; step < steps; step++ {
		resp, err := llm.Stream(ctx, r.Client, req, r.OnText)
		if err != nil {
			return nil, err
		}
		usage.Input += resp.Usage.Input
		usage.CacheRead += resp.Usage.CacheRead
		usage.CacheWrite += resp.Usage.CacheWrite
		usage.Output += resp.Usage.Output
		if usage.Output > budget {
			r.Transcript = req.Messages
			return nil, fmt.Errorf("token budget exhausted")
		}
		if ttft == 0 {
			ttft = resp.TTFT
		}
		if len(resp.ToolCalls) == 0 {
			resp.Usage = usage
			resp.TTFT = ttft
			req.Messages = append(req.Messages, llm.Message{Role: "assistant", Text: resp.Text})
			r.Transcript = req.Messages
			return resp, nil
		}
		req.Messages = append(req.Messages, llm.Message{
			Role: "assistant", Text: resp.Text, ToolCalls: resp.ToolCalls,
		})
		for _, call := range resp.ToolCalls {
			res := r.runOne(ctx, call)
			req.Messages = append(req.Messages, llm.Message{
				Role: "tool", ToolCallID: call.ID, Text: formatForModel(res),
			})
		}
	}
	r.Transcript = req.Messages
	return nil, fmt.Errorf("no finish after %d tool-call steps; stopping to avoid an infinite loop", steps)
}

func (r *Runner) runOne(ctx context.Context, call llm.ToolCall) Result {
	res := Execute(ctx, r.Exec, r.Tools, call)
	if r.OnTool != nil {
		r.OnTool(call, res)
	}
	return res
}
