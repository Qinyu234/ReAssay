package compaction

import (
	"strings"
	"unicode/utf8"

	"reassay/store"
)

const defaultBytes = 24000

const maxMessageBytes = 6000

const maxToolResultBytes = 2000

const maxToolArgsBytes = 1000

type Boundary struct {
	Seq     int64
	Summary string
}

func Latest(events []store.Event) Boundary {
	found := false
	var newest store.Event
	for _, event := range events {
		if event.Type != "compact" {
			continue
		}
		if !found || event.Seq >= newest.Seq {
			newest = event
			found = true
		}
	}
	if !found {
		return Boundary{}
	}
	summary := newest.Content
	if strings.TrimSpace(summary) == "" && newest.Compact != nil {
		summary = newest.Compact.Summary
	}
	return Boundary{Seq: newest.Seq, Summary: summary}
}

func Tail(events []store.Event, boundary *Boundary) []store.Event {
	if boundary == nil || boundary.Seq <= 0 {
		return append([]store.Event(nil), events...)
	}
	var tail []store.Event
	for _, event := range events {
		if event.Seq > boundary.Seq {
			tail = append(tail, event)
		}
	}
	return tail
}

func Older(events []store.Event, boundary *Boundary, keepLast int) []store.Event {
	tail := Tail(events, boundary)
	if keepLast < 0 {
		keepLast = 0
	}
	total := 0
	for _, event := range tail {
		if isMessage(event) {
			total++
		}
	}
	drop := total - keepLast
	if drop <= 0 {
		return nil
	}
	if drop >= total {
		return append([]store.Event(nil), tail...)
	}
	seen := 0
	for index, event := range tail {
		if !isMessage(event) {
			continue
		}
		if seen == drop {
			return append([]store.Event(nil), tail[:index]...)
		}
		seen++
	}
	return nil
}

func Transcript(events []store.Event, maxBytes int) string {
	if maxBytes <= 0 {
		maxBytes = defaultBytes
	}
	var builder strings.Builder
	names := make(map[string]string)
	for _, event := range events {
		switch event.Type {
		case "kill":
			continue
		case "compact":
			summary := compactSummary(event)
			if summary == "" {
				continue
			}
			builder.WriteString("摘要: ")
			builder.WriteString(head(summary, maxMessageBytes))
			builder.WriteString("\n\n")
		case "message", "user", "assistant", "tool":
			writeTranscriptEvent(&builder, event, names)
		}
	}
	return tail(builder.String(), maxBytes)
}

func compactSummary(event store.Event) string {
	if strings.TrimSpace(event.Content) != "" {
		return event.Content
	}
	if event.Compact != nil {
		return event.Compact.Summary
	}
	return ""
}

func writeTranscriptEvent(builder *strings.Builder, event store.Event, names map[string]string) {
	role := event.Role
	if role == "" {
		role = event.Type
	}
	switch role {
	case "user":
		if strings.TrimSpace(event.Content) != "" {
			builder.WriteString("用户: ")
			builder.WriteString(head(event.Content, maxMessageBytes))
			builder.WriteString("\n\n")
		}
	case "assistant":
		if strings.TrimSpace(event.Content) != "" {
			builder.WriteString("助手: ")
			builder.WriteString(head(event.Content, maxMessageBytes))
			builder.WriteString("\n\n")
		}
		for _, call := range event.ToolCalls {
			names[call.ID] = call.Name
			builder.WriteString("助手调用工具: ")
			builder.WriteString(call.Name)
			if strings.TrimSpace(call.Arguments) != "" {
				builder.WriteString(" ")
				builder.WriteString(head(call.Arguments, maxToolArgsBytes))
			}
			builder.WriteString("\n\n")
		}
	case "tool":
		name := names[event.ToolCallID]
		builder.WriteString("工具结果")
		if name != "" {
			builder.WriteString(" ")
			builder.WriteString(name)
		}
		builder.WriteString(": ")
		builder.WriteString(head(event.Content, maxToolResultBytes))
		builder.WriteString("\n\n")
	default:
		if strings.TrimSpace(event.Content) != "" {
			builder.WriteString("消息: ")
			builder.WriteString(head(event.Content, maxMessageBytes))
			builder.WriteString("\n\n")
		}
	}
}

func Deterministic(events []store.Event, maxBytes int) string {
	if maxBytes <= 0 {
		maxBytes = defaultBytes
	}
	goal := ""
	changed := newOrdered()
	read := newOrdered()
	commands := newOrdered()
	var todo []store.TodoItem
	for _, event := range events {
		if event.Type == "kill" {
			continue
		}
		if goal == "" && isMessage(event) {
			role := event.Role
			if role == "" {
				role = event.Type
			}
			if role == "user" && strings.TrimSpace(event.Content) != "" {
				goal = event.Content
			}
		}
		for _, path := range event.FsChanged {
			if strings.TrimSpace(path) != "" {
				changed.add(path)
			}
		}
		if event.Read != nil && strings.TrimSpace(event.Read.Path) != "" {
			read.add(event.Read.Path)
		}
		if event.Operation != nil {
			if strings.TrimSpace(event.Operation.Path) != "" {
				if event.Operation.Writes {
					changed.add(event.Operation.Path)
				} else {
					read.add(event.Operation.Path)
				}
			}
			if strings.TrimSpace(event.Operation.Command) != "" {
				commands.add(event.Operation.Command)
			}
		}
		if len(event.Items) > 0 {
			todo = event.Items
		}
	}

	var builder strings.Builder
	builder.WriteString("目标：")
	if strings.TrimSpace(goal) == "" {
		builder.WriteString("（未记录）")
	} else {
		builder.WriteString(head(goal, maxMessageBytes))
	}
	builder.WriteString("\n\n改动文件：\n")
	writeOrdered(&builder, changed.values)
	builder.WriteString("\n读取文件：\n")
	writeOrdered(&builder, read.values)
	builder.WriteString("\n执行命令：\n")
	writeOrdered(&builder, commands.values)
	builder.WriteString("\n待办：\n")
	if len(todo) == 0 {
		builder.WriteString("- （无）\n")
	} else {
		for _, item := range todo {
			if item.Status == "done" {
				builder.WriteString("- [x] ")
			} else {
				builder.WriteString("- [ ] ")
			}
			builder.WriteString(item.Content)
			builder.WriteString("\n")
		}
	}
	builder.WriteString("\n剩余工作：\n")
	remaining := 0
	for _, item := range todo {
		if item.Status == "done" {
			continue
		}
		builder.WriteString("- ")
		builder.WriteString(item.Content)
		builder.WriteString("\n")
		remaining++
	}
	if remaining == 0 {
		builder.WriteString("- （无）\n")
	}
	return head(builder.String(), maxBytes)
}

func ShouldCompact(used, limit int) bool {
	return limit > 0 && used >= limit
}

func isMessage(event store.Event) bool {
	switch event.Type {
	case "message", "user", "assistant", "tool":
		return true
	}
	return false
}

type ordered struct {
	values []string
	seen   map[string]bool
}

func newOrdered() *ordered {
	return &ordered{seen: make(map[string]bool)}
}

func (o *ordered) add(value string) {
	if o.seen[value] {
		return
	}
	o.seen[value] = true
	o.values = append(o.values, value)
}

func writeOrdered(builder *strings.Builder, values []string) {
	if len(values) == 0 {
		builder.WriteString("- （无）\n")
		return
	}
	for _, value := range values {
		builder.WriteString("- ")
		builder.WriteString(value)
		builder.WriteString("\n")
	}
}

func head(value string, limit int) string {
	if limit <= 0 || len(value) <= limit {
		return value
	}
	marker := "…"
	if limit <= len(marker) {
		return ""
	}
	budget := limit - len(marker)
	end := budget
	for end > 0 && !utf8.RuneStart(value[end]) {
		end--
	}
	return value[:end] + marker
}

func tail(value string, limit int) string {
	if limit <= 0 || len(value) <= limit {
		return value
	}
	marker := "…"
	if limit <= len(marker) {
		return ""
	}
	budget := limit - len(marker)
	start := len(value) - budget
	for start < len(value) && !utf8.RuneStart(value[start]) {
		start++
	}
	return marker + value[start:]
}
