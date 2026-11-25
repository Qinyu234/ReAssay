package llm

import (
	"strings"
	"time"
)

type decoder struct {
	text    strings.Builder
	model   string
	usage   Usage
	start   time.Time
	ttft    time.Duration
	onDelta func(string)
	parts   map[int]*partialCall
}

type partialCall struct {
	id   string
	name string
	args strings.Builder
}

func (d *decoder) part(index int) *partialCall {
	if d.parts == nil {
		d.parts = map[int]*partialCall{}
	}
	p, ok := d.parts[index]
	if !ok {
		p = &partialCall{}
		d.parts[index] = p
	}
	return p
}

func (d *decoder) toolCalls() []ToolCall {
	if len(d.parts) == 0 {
		return nil
	}
	out := make([]ToolCall, 0, len(d.parts))
	for i := 0; i < len(d.parts); i++ {
		p, ok := d.parts[i]
		if !ok {
			continue
		}
		out = append(out, ToolCall{ID: p.id, Name: p.name, Arguments: p.args.String()})
	}
	return out
}

func (d *decoder) delta(s string) {
	if s == "" {
		return
	}
	if d.ttft == 0 {
		d.ttft = time.Since(d.start)
	}
	d.text.WriteString(s)
	if d.onDelta != nil {
		d.onDelta(s)
	}
}
