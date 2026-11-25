package agent

import (
	"context"
	"reassay/llm"
)

func badArguments(call llm.ToolCall, err error) Result {
	return Result{Output: "cannot parse arguments: " + err.Error() + "\nraw arguments: " + call.Arguments, ExitCode: -1}
}
func (r *Runner) runOne(ctx context.Context, call llm.ToolCall) Result {
	res := Execute(ctx, r.Exec, r.Tools, call)
	if r.OnTool != nil {
		r.OnTool(call, res)
	}
	return res
}
