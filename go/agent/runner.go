package agent

import (
	"context"
	"fmt"

	"reassay/llm"
)

func (r *Runner) Run(ctx context.Context, req llm.Request) (*llm.Response, error) {
	if r.Exec == nil {
		return nil, fmt.Errorf("no executor: tool calls cannot be dispatched")
	}
	steps := r.MaxSteps
	if steps <= 0 {
		steps = 24
	}
	budget := r.MaxOutputTokens
	if budget <= 0 {
		budget = 32000
	}
	return r.run(ctx, req, steps, budget)
}
