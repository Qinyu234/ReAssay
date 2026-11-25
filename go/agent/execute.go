package agent

import (
	"context"
	"fmt"
	"time"

	"reassay/llm"
)

func Execute(ctx context.Context, exec Executor, tools Toolbox, call llm.ToolCall) Result {
	start := time.Now()
	var res Result
	switch call.Name {
	case "bash":
		command, err := parseCommand(call.Arguments)
		switch {
		case err != nil:
			res = badArguments(call, err)
		case exec == nil:
			res = Result{Output: "no executor: bash cannot be dispatched", ExitCode: -1}
		default:
			res = exec.Run(ctx, command, call.ID)
		}
	default:
		res = executeTool(ctx, tools, call)
	}
	if res.Wall == 0 {
		res.Wall = time.Since(start)
	}
	return res
}

func badArguments(call llm.ToolCall, err error) Result {
	return Result{
		Output:   "cannot parse arguments: " + err.Error() + "\nraw arguments: " + call.Arguments,
		ExitCode: -1,
	}
}

func (r *Runner) runOne(ctx context.Context, call llm.ToolCall) Result {
	res := Execute(ctx, r.Exec, r.Tools, call)
	if r.OnTool != nil {
		r.OnTool(call, res)
	}
	return res
}
