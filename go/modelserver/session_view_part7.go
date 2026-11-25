package modelserver

import "reassay/store"

func sameAssistant(left, right store.Event) bool {
	return _raAll(func() bool {
		return left.Content == right.Content
	}, func() bool {
		return left.ToolCallID ==
			right.ToolCallID
	}, func() bool {
		return len(left.ToolCalls) == len(right.ToolCalls)
	})
}
