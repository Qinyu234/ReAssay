package agent

import (
	"context"
	"fmt"
	"strings"

	"reassay/llm"
)

func executeTool(ctx context.Context, tools Toolbox, call llm.ToolCall) Result {
	if tools == nil {
		return Result{Output: fmt.Sprintf("unknown tool: %s", call.Name), ExitCode: -1}
	}
	switch call.Name {
	case "read":
		path, offset, limit, err := parseRead(call.Arguments)
		if err != nil {
			return badArguments(call, err)
		}
		return tools.Read(ctx, path, offset, limit)
	case "write":
		path, content, err := parseWrite(call.Arguments)
		if err != nil {
			return badArguments(call, err)
		}
		return tools.Write(ctx, call.ID, path, content)
	case "edit":
		path, old, new, err := parseEdit(call.Arguments)
		if err != nil {
			return badArguments(call, err)
		}
		return tools.Edit(ctx, call.ID, path, old, new)
	case "todo":
		items, err := parseTodo(call.Arguments)
		if err != nil {
			return badArguments(call, err)
		}
		return tools.Todo(ctx, items)
	default:
		return Result{Output: fmt.Sprintf("unknown tool: %s", call.Name), ExitCode: -1}
	}
}
