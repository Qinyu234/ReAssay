package mcpserver

import (
	"reassay/executor"
	"reassay/modelserver"
	"reassay/scheduler"
	"reassay/store"
)

func (r *sessionRun) toolBatch() []store.Event {
	reply := r.messages[len(r.messages)-1]
	calls := reply.ToolCalls
	batch := make([]store.Event, 0, 1+len(calls)*3)
	batch = append(batch, r.newEvent(store.Event{
		Type: "message", Dir: "in", Role: "assistant", Content: reply.Text,
		ToolCalls: storeToolCalls(calls),
	}))
	outcomes, err := r.server.scheduleToolCalls(r.ctx, r.capability, calls)
	if err == nil {
		r.appendScheduled(&batch, calls, outcomes)
	} else {
		r.appendSequential(&batch, calls)
	}
	return batch
}

func (r *sessionRun) appendScheduled(batch *[]store.Event, calls []modelserver.ToolCall, outcomes []scheduler.Outcome) {
	for _, outcome := range outcomes {
		if outcome.Index < 0 || outcome.Index >= len(calls) {
			continue
		}
		call := calls[outcome.Index]
		value, ok := outcome.Value.(scheduledToolResult)
		if !ok {
			value.res = executor.Result{Output: "scheduled tool did not return a result", ExitCode: -1}
			if outcome.Err != nil {
				value.res.Output = "scheduled tool did not complete: " + outcome.Err.Error()
			}
		}
		r.recordToolEvents(batch, call, value.op, value.res)
	}
}

func (r *sessionRun) appendSequential(batch *[]store.Event, calls []modelserver.ToolCall) {
	for _, call := range calls {
		if call.Name == "subagent" {
			r.appendSubagent(batch, call)
			continue
		}
		toolCall := executor.Call{ID: call.ID, Name: call.Name, Arguments: call.Arguments}
		op, res := r.capability.Execute(r.ctx, toolCall)
		r.recordToolEvents(batch, call, op, res)
	}
}

func (r *sessionRun) recordToolEvents(batch *[]store.Event, call modelserver.ToolCall, op executor.Operation, res executor.Result) {
	events := buildToolEvents(call, op, res, r.newEvent)
	*batch = append(*batch, events.batch...)
	r.readsCount += events.reads
	r.executions = append(r.executions, events.execution)
	r.messages = append(r.messages, events.message)
}

func (r *sessionRun) appendSubagent(batch *[]store.Event, call modelserver.ToolCall) {
	selection := r.selection
	outcome := r.server.runSubagent(r.ctx, selection.session, selection.provider, selection.model,
		selection.steps, selection.bound, r.capability, r.tree, call, r.newEvent)
	r.usage.Input += outcome.Usage.Input
	r.usage.Cached += outcome.Usage.Cached
	r.usage.CacheWrite += outcome.Usage.CacheWrite
	r.usage.Output += outcome.Usage.Output
	r.usage.Reasoning += outcome.Usage.Reasoning
	r.modelMs += outcome.ModelMs
	r.modelTTFT += outcome.ModelTTFT
	r.readsCount += outcome.Reads
	r.children = append(r.children, outcome.Children...)
	if outcome.Spawn != nil {
		*batch = append(*batch, *outcome.Spawn)
	}
	if outcome.Result != nil {
		*batch = append(*batch, *outcome.Result)
	}
	toolEvent := store.Event{
		Type: "message", Dir: "out", Role: "tool", Content: outcome.Text, ToolCallID: call.ID,
	}
	*batch = append(*batch, r.newEvent(toolEvent))
	r.executions = append(r.executions, execution{
		Call: call.ID, Tool: call.Name, Exit: outcome.Exit, Output: outcome.Text,
	})
	r.messages = append(r.messages, modelserver.Message{
		Role: "tool", ToolCallID: call.ID, Text: outcome.Text,
	})
}
