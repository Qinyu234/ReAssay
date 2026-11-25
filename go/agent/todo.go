package agent

import (
	"context"
	"fmt"
	"strings"

	"reassay/store"
)

func (f Files) Todo(_ context.Context, items []TodoItem) Result {
	if len(items) > maxTodoItems {
		return Result{Output: fmt.Sprintf("todo: at most %d items", maxTodoItems), ExitCode: 1}
	}
	fixed := make([]TodoItem, len(items))
	for index, item := range items {
		if strings.TrimSpace(item.Content) == "" {
			return Result{Output: "todo: content must not be empty", ExitCode: 1}
		}
		status, ok := normalizeStatus(item.Status)
		if !ok {
			return Result{Output: "todo: status must be pending / in_progress / done", ExitCode: 1}
		}
		fixed[index] = TodoItem{Content: item.Content, Status: status}
	}
	return Result{Output: store.RenderTodo(fixed), Todo: fixed}
}

func normalizeStatus(status string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "pending", "todo", "open":
		return "pending", true
	case "in_progress", "in-progress", "doing", "active":
		return "in_progress", true
	case "done", "completed", "complete", "finished":
		return "done", true
	}
	return "", false
}
