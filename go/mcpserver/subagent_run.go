package mcpserver

import (
	"context"
	"fmt"
	"strings"

	"reassay/modelserver"
	"reassay/store"
)

func (s *Server) runSubagent(
	ctx context.Context, parent *store.Session, provider, model string, parentSteps int,
	bound *boundConfiguration, capability *capabilityOps, tree *subagentTree,
	call modelserver.ToolCall, newEvent func(store.Event) store.Event,
) subagentOutcome {
	fail := func(message string) subagentOutcome {
		return subagentOutcome{Text: message, Exit: 1}
	}
	args, message := parseSubagent(call)
	if message != "" {
		return fail(message)
	}
	if message := validateSubagent(parent, capability, tree); message != "" {
		return fail(message)
	}
	childBound, message := s.subagentConfiguration(bound, strings.TrimSpace(args.Persona))
	if message != "" {
		return fail(message)
	}
	childSteps := subagentSteps(parentSteps, args.MaxSteps)
	depth := parent.Header.Depth + 1
	delegate := depth < defaultMaxDepth
	child, childCapability, spawn, message := s.startSubagent(ctx, parent, provider, model, depth, delegate, args, capability, tree, newEvent)
	if message != "" {
		return fail(message)
	}
	outcome := subagentOutcome{Exit: 0, Spawn: &spawn, Children: []string{child.ID()}}
	childSelection := &sendSelection{
		session: child, bound: childBound, provider: provider, model: model, steps: childSteps,
	}
	childResult, failure := s.runSession(ctx, childSelection, childCapability, tree, s.eventMaker(ctx, child))
	return completeSubagent(outcome, childResult, failure, depth, newEvent)
}

func (s *Server) startSubagent(
	ctx context.Context, parent *store.Session, provider, model string, depth int, delegate bool,
	args subagentArgs, capability *capabilityOps, tree *subagentTree, newEvent func(store.Event) store.Event,
) (*store.Session, *capabilityOps, store.Event, string) {
	child, err := s.store.CreateChild(parent.Header.Cwd, provider, model, parent.ID(), depth)
	if err != nil {
		return nil, nil, store.Event{}, "failed to create child session: " + err.Error()
	}
	childCapability, err := capability.Attenuate(child.ID(), delegate)
	if err != nil {
		return nil, nil, store.Event{}, "failed to attenuate subagent capability: " + err.Error()
	}
	tree.remaining--
	childEvent := s.eventMaker(ctx, child)
	promptEvent := childEvent(store.Event{Type: "message", Dir: "out", Role: "user", Content: args.Prompt})
	if err := child.Append(promptEvent); err != nil {
		return nil, nil, store.Event{}, "subagent prompt was not written to the session: " + err.Error()
	}
	spawn := newEvent(store.Event{
		Type: "spawn", Dir: "out", Child: child.ID(), Depth: depth,
		Persona: strings.TrimSpace(args.Persona), Capability: childCapability.Digest(), Content: args.Prompt,
	})
	return child, childCapability, spawn, ""
}

func completeSubagent(outcome subagentOutcome, childResult runResult, failure *runFailure, depth int, newEvent func(store.Event) store.Event) subagentOutcome {
	childID := outcome.Children[0]
	if failure != nil {
		outcome.Exit = 1
		outcome.Text = "subagent failed: " + failure.Message
		result := newEvent(store.Event{
			Type: "result", Dir: "in", Child: childID, Content: outcome.Text, Warning: failure.Message,
		})
		outcome.Result = &result
		return outcome
	}
	outcome.Usage = childResult.Usage
	outcome.ModelMs = childResult.Ms
	outcome.ModelTTFT = childResult.TTFT
	outcome.Reads = childResult.Reads
	outcome.Children = append(outcome.Children, childResult.Children...)
	outcome.Text = fmt.Sprintf(
		"Subagent %s (depth %d) finished.\n%s\nUsage: input %d, cache read %d, cache write %d, output %d, reasoning %d.",
		childID, depth, childResult.Text, childResult.Usage.Input, childResult.Usage.Cached,
		childResult.Usage.CacheWrite, childResult.Usage.Output, childResult.Usage.Reasoning,
	)
	result := newEvent(store.Event{Type: "result", Dir: "in", Child: childID, Content: childResult.Text})
	if childResult.Stopped == "max_steps" {
		result.Warning = "subagent reached its step limit"
	}
	outcome.Result = &result
	return outcome
}
