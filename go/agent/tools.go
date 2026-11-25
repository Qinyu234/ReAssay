package agent

import (
	"context"
	"fmt"
	"strings"

	"reassay/filesystem"
	"reassay/llm"
	"reassay/store"
)

type TodoItem = store.TodoItem

const maxTodoItems = 50

type Toolbox interface {
	Read(ctx context.Context, path string, offset, limit int) Result
	Write(ctx context.Context, call, path, content string) Result
	Edit(ctx context.Context, call, path, old, new string) Result
	Todo(ctx context.Context, items []TodoItem) Result
}

type Files struct {
	Manager *filesystem.Manager
}

func (f Files) Read(_ context.Context, path string, offset, limit int) Result {
	return fromReply(f.Manager.Read(path, offset, limit))
}

func (f Files) Write(ctx context.Context, call, path, content string) Result {
	return fromReply(f.Manager.Write(ctx, path, content, call))
}

func (f Files) Edit(ctx context.Context, call, path, old, new string) Result {
	return fromReply(f.Manager.Edit(ctx, path, old, new, call))
}

func fromReply(reply filesystem.Reply) Result {
	res := Result{
		Output: reply.Output, ExitCode: reply.Exit, Wall: reply.Wall,
		Seq: reply.Seq, Changed: reply.Changed, Group: reply.Group,
		Atoms: reply.Atoms, Cwd: reply.Cwd, Reads: reply.Reads,
	}
	if reply.Err != nil {
		if res.Output != "" && !strings.HasSuffix(res.Output, "\n") {
			res.Output += "\n"
		}
		res.Output += reply.Err.Error()
	}
	return res
}
