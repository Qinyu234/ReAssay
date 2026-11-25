package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"reassay/agent"
	"reassay/filesystem"
	"reassay/llm"
	"reassay/store"
)

func buildRequest(opts msgOptions, text, system string, messages []store.Event) llm.Request {
	req := llm.Request{
		Provider: opts.provider, Model: opts.model, System: system, MaxTokens: opts.maxTokens,
	}
	if opts.temperature >= 0 {
		req.Temperature = &opts.temperature
	}
	for _, ev := range messages {
		m := llm.Message{Role: ev.Role, Text: ev.Content, ToolCallID: ev.ToolCallID}
		for _, tc := range ev.ToolCalls {
			m.ToolCalls = append(m.ToolCalls, llm.ToolCall{ID: tc.ID, Name: tc.Name, Arguments: tc.Arguments})
		}
		req.Messages = append(req.Messages, m)
	}
	req.Messages = append(req.Messages, llm.Message{Role: "user", Text: text})
	if opts.tools {
		req.Tools = agent.Tools()
	}
	return req
}

func callModel(ctx context.Context, opts msgOptions, req llm.Request, client *llm.Client, manager *filesystem.Manager, start time.Time) (*llm.Response, []llm.Message, map[string]agent.Result, time.Duration, error) {
	if opts.tools {
		fsByCall := make(map[string]agent.Result)
		runner := &agent.Runner{
			Client: client, Exec: agent.FS{Manager: manager}, Tools: agent.Files{Manager: manager},
			OnText: func(d string) { fmt.Print(d) }, OnTool: printToolCall(fsByCall),
		}
		resp, err := runner.Run(ctx, req)
		if err == nil {
			fmt.Println()
		}
		return resp, runner.Transcript, fsByCall, time.Since(start), err
	}
	if opts.stream {
		resp, err := llm.Stream(ctx, client, req, func(d string) { fmt.Print(d) })
		if err == nil {
			fmt.Println()
		}
		return resp, nil, nil, time.Since(start), err
	}
	resp, err := llm.Call(ctx, client, req)
	if err == nil {
		fmt.Println(resp.Text)
	}
	return resp, nil, nil, time.Since(start), err
}

func printToolCall(results map[string]agent.Result) func(llm.ToolCall, agent.Result) {
	return func(call llm.ToolCall, res agent.Result) {
		results[call.ID] = res
		if call.Name == "todo" {
			fmt.Fprintf(os.Stderr, "\n  ⟩ todo\n    %s\n%s\n", atomNote(res), strings.TrimRight(res.Output, "\n"))
			return
		}
		fmt.Fprintf(os.Stderr, "\n  ⟩ %s %s\n    %s\n", call.Name, firstLine(call.Arguments), atomNote(res))
	}
}

func logTurn(session *store.Session, history []store.Event, messages []store.Event, text string, resp *llm.Response, transcript []llm.Message, fsResults map[string]agent.Result, elapsed time.Duration, err error, raw bool) error {
	fresh := transcript
	if len(fresh) > len(messages) {
		fresh = fresh[len(messages):]
	}
	if err != nil {
		if len(fresh) > 0 {
			partial := toEvents(fresh, &llm.Response{}, elapsed, store.LastID(history), fsResults)
			if appendErr := session.Append(partial...); appendErr != nil {
				return fmt.Errorf("%s (and the log could not be written either: %s)", err, appendErr)
			}
		}
		return err
	}
	if resp == nil {
		return fmt.Errorf("no answer was received this turn (resp is nil)")
	}
	if transcript == nil {
		transcript = []llm.Message{{Role: "user", Text: text}, {Role: "assistant", Text: resp.Text}}
	}
	if err := session.Append(toEvents(fresh, resp, elapsed, store.LastID(history), fsResults)...); err != nil {
		return fmt.Errorf("got the answer, but writing the log failed: %w", err)
	}
	if raw && len(resp.Raw) > 0 {
		fmt.Fprintf(os.Stderr, "%s\n", resp.Raw)
	}
	fmt.Fprintf(os.Stderr, "— %s [%s] | input %d uncached + %d cached | output %d | TTFT %s | total %s | %.0f tok/s\n",
		resp.Model, session.ID(), resp.Usage.Input, resp.Usage.CacheRead, resp.Usage.Output,
		ms(resp.TTFT), ms(elapsed), tokPerSec(resp.Usage.Output, elapsed))
	return nil
}
