package mcpserver

import (
	"reassay/executor"
	"reassay/modelserver"
	"reassay/store"
)

type scheduledToolResult struct {
	op  executor.Operation
	res executor.Result
}

type toolEvents struct {
	batch     []store.Event
	reads     int
	execution execution
	message   modelserver.Message
}

func buildToolEvents(call modelserver.ToolCall, op executor.Operation, res executor.Result, newEvent func(store.Event) store.Event) toolEvents {
	events := toolEvents{}
	if len(res.Todo) > 0 {
		events.batch = append(events.batch, newEvent(store.Event{
			Type: "todo", Dir: "in", Items: res.Todo,
		}))
	}
	for _, read := range res.Reads {
		ref := store.ReadRef{
			Path: read.Path, Digest: read.Digest, Bytes: read.Bytes, Lines: read.Lines,
			Offset: read.Offset, Limit: read.Limit, Via: read.Via, Call: read.Call, Dir: read.Dir,
		}
		if ref.Call == "" {
			ref.Call = call.ID
		}
		events.batch = append(events.batch, newEvent(store.Event{
			Type: "read", Dir: "out", Read: &ref,
		}))
		events.reads++
	}
	modelText := executor.FormatResult(res)
	toolEvent := store.Event{
		Type: "message", Dir: "out", Role: "tool", Content: modelText, ToolCallID: call.ID,
		FsSeq: res.Seq, FsChanged: res.Changed, FsGroup: res.Group, Operation: storeOperation(op),
	}
	if op.TraceID != "" {
		toolEvent.TraceID, toolEvent.SpanID = op.TraceID, op.SpanID
	}
	for _, atom := range res.Atoms {
		toolEvent.FsAtoms = append(toolEvent.FsAtoms, store.AtomRef{
			Stage: atom.Stage, Seq: atom.Seq, Exit: atom.Exit, Skipped: atom.Skipped,
		})
	}
	events.batch = append(events.batch, newEvent(toolEvent))
	events.execution = execution{
		Call: call.ID, Tool: call.Name, Exit: res.ExitCode, FsSeq: res.Seq, Output: res.Output,
		Denied: op.Denied, Operation: storeOperation(op),
	}
	events.message = modelserver.Message{Role: "tool", ToolCallID: call.ID, Text: modelText}
	return events
}
