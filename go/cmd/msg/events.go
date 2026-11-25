package main

import (
	"fmt"
	"strings"
	"time"

	"reassay/agent"
	"reassay/filesystem"
	"reassay/llm"
	"reassay/store"
)

func toEvents(msgs []llm.Message, final *llm.Response, elapsed time.Duration, parent string, fsResults map[string]agent.Result) []store.Event {
	out := make([]store.Event, 0, len(msgs))
	for _, m := range msgs {
		if m.Role == "tool" {
			if res, ok := fsResults[m.ToolCallID]; ok {
				out = appendToolSideEvents(out, m.ToolCallID, res, &parent)
			}
		}
		ev := store.Event{
			Type: "message", Dir: direction(m.Role), ID: store.NewID(), Parent: parent,
			Role: m.Role, Content: m.Text, ToolCallID: m.ToolCallID,
		}
		parent = ev.ID
		if res, ok := fsResults[m.ToolCallID]; ok && m.Role == "tool" {
			ev.FsSeq = res.Seq
			ev.FsChanged = res.Changed
			ev.FsGroup = res.Group
			for _, atom := range res.Atoms {
				ev.FsAtoms = append(ev.FsAtoms, store.AtomRef{
					Stage: atom.Stage, Seq: atom.Seq, Exit: atom.Exit, Skipped: atom.Skipped,
				})
			}
		}
		for _, tc := range m.ToolCalls {
			ev.ToolCalls = append(ev.ToolCalls, store.ToolCall{ID: tc.ID, Name: tc.Name, Arguments: tc.Arguments})
		}
		out = append(out, ev)
	}
	if n := len(out); n > 0 {
		out[n-1].Ms = int(elapsed.Milliseconds())
		out[n-1].TTFTMs = int(final.TTFT.Milliseconds())
		out[n-1].Input = final.Usage.Input
		out[n-1].Cached = final.Usage.CacheRead
		out[n-1].CacheWrite = final.Usage.CacheWrite
		out[n-1].Output = final.Usage.Output
	}
	return out
}

func appendToolSideEvents(out []store.Event, call string, res agent.Result, parent *string) []store.Event {
	if len(res.Todo) > 0 {
		todo := store.Event{Type: "todo", Dir: "in", ID: store.NewID(), Parent: *parent, Items: res.Todo}
		*parent = todo.ID
		out = append(out, todo)
	}
	for _, read := range res.Reads {
		ref := readRef(read)
		if ref.Call == "" {
			ref.Call = call
		}
		ev := store.Event{Type: "read", Dir: "out", ID: store.NewID(), Parent: *parent, Read: ref}
		*parent = ev.ID
		out = append(out, ev)
	}
	return out
}

func readRef(read filesystem.Read) *store.ReadRef {
	return &store.ReadRef{
		Path: read.Path, Digest: read.Digest, Bytes: read.Bytes, Lines: read.Lines,
		Offset: read.Offset, Limit: read.Limit, Via: read.Via, Call: read.Call, Dir: read.Dir,
	}
}

func direction(role string) string {
	if role == "assistant" {
		return "in"
	}
	return "out"
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	if len(s) > 100 {
		s = s[:100] + "…"
	}
	return s
}

func ms(d time.Duration) string {
	if d <= 0 {
		return "—"
	}
	return fmt.Sprintf("%dms", d.Milliseconds())
}

func tokPerSec(tokens int, d time.Duration) float64 {
	if d <= 0 {
		return 0
	}
	return float64(tokens) / d.Seconds()
}
