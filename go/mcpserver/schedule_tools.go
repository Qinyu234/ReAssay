package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"reassay/executor"
	"reassay/modelserver"
	"reassay/scheduler"
)

func (s *Server) scheduleToolCalls(ctx context.Context, capability *capabilityOps, calls []modelserver.ToolCall) ([]scheduler.Outcome, error) {
	if capability == nil {
		return nil, errors.New("mcpserver: scheduling requires a capability")
	}
	if len(calls) < 2 {
		return nil, errors.New("mcpserver: scheduling requires multiple tool calls")
	}
	tasks := make([]scheduler.Task, 0, len(calls))
	for _, call := range calls {
		if call.Name == "subagent" {
			return nil, errors.New("mcpserver: subagent calls stay sequential")
		}
		current := call
		readPaths, writePaths := toolPaths(current)
		tasks = append(tasks, scheduler.Task{
			ID: current.ID, ReadPaths: readPaths, WritePaths: writePaths,
			Run: func(ctx context.Context) (any, error) {
				op, res := capability.Execute(ctx, executor.Call{
					ID: current.ID, Name: current.Name, Arguments: current.Arguments,
				})
				res.Output = scheduler.CapOutput(res.Output, scheduledOutputBytes)
				return scheduledToolResult{op: op, res: res}, nil
			},
		})
	}
	if len(tasks) != len(calls) {
		return nil, errors.New("mcpserver: failed to build scheduling tasks")
	}
	engine := scheduler.New(scheduler.Limits{
		MaxParallel: scheduledParallel, MaxTasks: len(tasks),
		MaxOutputBytes: scheduledOutputBytes, TaskTimeout: scheduledTimeout,
	})
	if engine == nil {
		return nil, errors.New("mcpserver: failed to create the scheduler")
	}
	return engine.Run(ctx, tasks), nil
}

type toolCallPath struct {
	Path string `json:"path"`
}

func toolPaths(call modelserver.ToolCall) ([]string, []string) {
	switch call.Name {
	case "read":
		path := toolPath(call.Arguments)
		if path == "" {
			path = "*"
		}
		return []string{path}, nil
	case "write", "edit":
		path := toolPath(call.Arguments)
		if path == "" {
			path = "*"
		}
		return nil, []string{path}
	case "bash":
		return nil, []string{"*"}
	case "todo":
		return nil, nil
	default:
		return nil, []string{"*"}
	}
}

func toolPath(arguments string) string {
	if strings.TrimSpace(arguments) == "" {
		return ""
	}
	var args toolCallPath
	if err := json.Unmarshal([]byte(arguments), &args); err != nil {
		return ""
	}
	return strings.TrimSpace(args.Path)
}
