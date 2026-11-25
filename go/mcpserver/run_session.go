package mcpserver

import (
	"context"

	"reassay/modelserver"
	"reassay/store"
)

type sessionRun struct {
	ctx        context.Context
	server     *Server
	selection  *sendSelection
	capability *capabilityOps
	tree       *subagentTree
	newEvent   func(store.Event) store.Event
	messages   []modelserver.Message
	tools      []modelserver.Tool
	toolList   []string
	result     runResult
	usage      sendUsage
	text       string
	stopped    string
	modelTTFT  int
	modelMs    int
	readsCount int
	executions []execution
	children   []string
}

func (s *Server) runSession(ctx context.Context, selection *sendSelection, capability *capabilityOps, tree *subagentTree, newEvent func(store.Event) store.Event) (runResult, *runFailure) {
	tools := s.execTools(selection.bound, capability, selection.session.Header.Depth)
	run := &sessionRun{
		ctx: ctx, server: s, selection: selection, capability: capability, tree: tree, newEvent: newEvent,
		messages: execHistory(selection.session), tools: tools, toolList: toolNames(tools),
		executions: make([]execution, 0),
	}
	return run.run()
}

func (r *sessionRun) run() (runResult, *runFailure) {
	for round := 0; round < r.selection.steps; round++ {
		if failure := r.modelRound(round); failure != nil {
			return r.result, failure
		}
		if r.stopped != "" {
			break
		}
		batch := r.toolBatch()
		if round == r.selection.steps-1 {
			batch[0] = annotateUsage(batch[0], r.usage, r.modelMs, r.modelTTFT)
		}
		if err := r.selection.session.Append(batch...); err != nil {
			return r.result, appendFailure(err)
		}
	}
	if r.stopped == "" {
		r.stopped = "max_steps"
	}
	r.result.Text = r.text
	r.result.Stopped = r.stopped
	r.result.Executions = r.executions
	r.result.Reads = r.readsCount
	r.result.Usage = r.usage
	r.result.TTFT = r.modelTTFT
	r.result.Ms = r.modelMs
	r.result.Children = r.children
	return r.result, nil
}
