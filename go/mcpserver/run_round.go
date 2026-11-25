package mcpserver

import (
	"net/http"
	"strings"

	"reassay/modelserver"
	"reassay/store"
)

func (r *sessionRun) modelRound(round int) *runFailure {
	context, err := r.server.DeriveWith(r.selection.session, 0, boundPrefix(r.selection.bound))
	if err != nil {
		return &runFailure{Status: http.StatusInternalServerError, Err: err, Message: err.Error()}
	}
	contextHash := digestContext(context.Text)
	r.result.ContextDigest = contextHash
	if err := r.selection.session.Append(r.contextEvent(contextHash)); err != nil {
		return appendFailure(err)
	}
	reply, err := r.server.model.Chat(r.ctx, r.chatRequest(context.Text, contextHash))
	if err != nil {
		return &runFailure{Status: http.StatusBadGateway, Err: err, Message: "model call failed: " + err.Error()}
	}
	r.addUsage(reply)
	if strings.TrimSpace(reply.Text) != "" {
		r.text = reply.Text
	}
	r.result.Steps++
	if len(reply.ToolCalls) == 0 {
		event := r.newEvent(store.Event{
			Type: "message", Dir: "in", Role: "assistant", Content: reply.Text,
			Ms: r.modelMs, TTFTMs: r.modelTTFT, Input: r.usage.Input, Cached: r.usage.Cached,
			CacheWrite: r.usage.CacheWrite, Output: r.usage.Output, Reasoning: r.usage.Reasoning,
		})
		if err := r.selection.session.Append(event); err != nil {
			return appendFailure(err)
		}
		r.stopped = "done"
		return nil
	}
	r.messages = append(r.messages, modelserver.Message{
		Role: "assistant", Text: reply.Text, ToolCalls: reply.ToolCalls,
	})
	return nil
}

func (r *sessionRun) contextEvent(hash string) store.Event {
	bound := r.selection.bound
	return r.newEvent(store.Event{
		Type: "context", Dir: "out", Configuration: configurationID(bound),
		ConfigurationRevision: configurationRevision(bound), ConfigurationDigest: configurationDigest(bound),
		ContextDigest: hash, Persona: boundPersonaID(bound), PersonaRevision: boundPersonaRevision(bound),
		PersonaDigest: boundPersonaDigest(bound), Tools: r.toolList,
	})
}

func (r *sessionRun) chatRequest(system, hash string) modelserver.ChatRequest {
	selection := r.selection
	request := modelserver.ChatRequest{
		ID: modelserver.NewRequestID(), Provider: selection.provider, Model: selection.model,
		System: system, Messages: r.messages, Tools: r.tools,
		Configuration: selection.configRef, ContextDigest: hash,
	}
	if selection.bound != nil {
		request.MaxTokens = selection.bound.MaxTokens
		request.Temperature = selection.bound.Temperature
	}
	return request
}

func (r *sessionRun) addUsage(reply *modelserver.ChatResponse) {
	r.usage.Input += reply.Usage.Input
	r.usage.Cached += reply.Usage.CacheRead
	r.usage.CacheWrite += reply.Usage.CacheWrite
	r.usage.Output += reply.Usage.Output
	r.usage.Reasoning += reply.Usage.Reasoning
	r.modelTTFT += reply.TTFTMs
	r.modelMs += reply.Ms
}

func annotateUsage(event store.Event, usage sendUsage, modelMs, modelTTFT int) store.Event {
	event.Ms = modelMs
	event.TTFTMs = modelTTFT
	event.Input = usage.Input
	event.Cached = usage.Cached
	event.CacheWrite = usage.CacheWrite
	event.Output = usage.Output
	event.Reasoning = usage.Reasoning
	return event
}
