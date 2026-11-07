package main

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The five content writers. Each declares an inverse as a command text built
// from what actually happened, per the two rules in cap_core.go.

var fromNameRe = regexp.MustCompile(`^from([0-9]+)$`)

// maxFrom bounds the @fromN ordinal. It is not an arbitrary number: the
// duplicate-key check is by name, so the name space has to be finite for the
// kernel to know which arguments are content references.
const maxFrom = 10

// ordinal sorts from2 before from10; sorting the names as strings would not.
func ordinal(name string) (int, string) {
	match := fromNameRe.FindStringSubmatch(name)
	if match == nil {
		return 0, name
	}
	n, _ := strconv.Atoi(match[1])
	return n, name
}

func init() {
	registerCapability("write", &Capability{
		Prefix: "write", Tool: "Write", Permission: PermWrite, Name: "write",
		Mutates: true, Meta: []string{CodeOverTombstoneArg, "from[0-9]*"},
		Summary: "write a whole file; the body comes from the instruction or from @from1=… @from2=…",
		Translate: func(args []string, meta map[string]string) (Request, error) {
			if len(args) == 0 {
				return Request{}, fmt.Errorf(`usage: write <path> "<content>" or write <path> @from1=<ref> …`)
			}
			if len(args) > 2 {
				return Request{}, fmt.Errorf(`usage: write <path> "<content>"`)
			}
			target, rest := args[0], args[1:]

			var pieces []Arg
			for name, value := range meta {
				if fromNameRe.MatchString(name) {
					pieces = append(pieces, Arg{Name: name, Value: value})
				}
			}
			sort.Slice(pieces, func(i, j int) bool {
				li, ni := ordinal(pieces[i].Name)
				lj, nj := ordinal(pieces[j].Name)
				if li != lj {
					return li < lj
				}
				return ni < nj
			})

			// The tombstone flag is not a body source, so it stays out of the
			// conflict check below.
			var overrideArg []Arg
			if override, ok := meta[CodeOverTombstoneArg]; ok {
				overrideArg = append(overrideArg, Arg{Name: CodeOverTombstoneArg, Value: override})
			}

			if len(pieces) > 0 {
				if len(rest) > 0 {
					// Both sources given: silently picking one would drop the
					// other without saying so.
					return Request{}, fmt.Errorf(
						"conflicting_content: the body and @from are exclusive (got %q and %s)",
						rest[0], pieces[0].Name)
				}
				return Request{Target: target, Args: append(pieces, overrideArg...)}, nil
			}
			if len(rest) == 0 {
				return Request{}, fmt.Errorf(`write needs a body: write <path> "<content>"; write "" to empty the file`)
			}
			return Request{Target: target, Args: append([]Arg{{Name: "data", Value: rest[0]}}, overrideArg...)}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			override, err := overTombstone(j.Request)
			if err != nil {
				return CapResult{}, err
			}
			if err := j.CheckTombstone(j.Request.Target, override); err != nil {
				return CapResult{}, err
			}
			text, _, err := j.Text(j.Request.Target)
			if err != nil {
				return CapResult{}, err
			}
			body := j.Request.Get("data")
			for _, arg := range j.Request.Args {
				if fromNameRe.MatchString(arg.Name) {
					// A content reference names another path in the world.
					piece, ok, err := j.Text(arg.Value)
					if err != nil {
						return CapResult{}, err
					}
					if !ok {
						return CapResult{}, fmt.Errorf("%w: @%s refers to absent path %s", ErrNoBlob, arg.Name, arg.Value)
					}
					body += piece
				}
			}
			// Stored bytes are LF: the same content arriving with CRLF must not
			// become a second blob.
			body = string(NormalizeNewlines([]byte(body)))
			blob, err := j.Store.Put([]byte(body))
			if err != nil {
				return CapResult{}, err
			}
			m := Mutation{
				Path: j.Request.Target, Args: j.Request.Args,
				Before: text, After: body, BeforeBlob: j.World[j.Request.Target], AfterBlob: blob,
			}
			return CapResult{Mutation: m, Changes: m.changes()}, nil
		},
		Inverse: func(m Mutation) (string, error) {
			if !m.Existed() {
				// Nothing was there before: removing the name is the original
				// state. This must be checked first, because `write p ""` on an
				// absent path does change the world (it creates an empty file)
				// while before == after == "".
				return "delete_path " + m.Path, nil
			}
			if m.Before == m.After {
				return "", nil
			}
			return ContentRestore(m, "")
		},
	})

	registerCapability("write_blob", &Capability{
		Prefix: "write_blob", Tool: "WriteBlob", Permission: PermWrite, Name: "write_blob",
		Mutates: true, Meta: []string{CodeOverTombstoneArg},
		Summary: "put bytes already in the object store at a path (the content-address container; returns no body)",
		Translate: func(args []string, meta map[string]string) (Request, error) {
			if len(args) != 2 {
				return Request{}, fmt.Errorf("usage: write_blob <path> <blob>")
			}
			out := []Arg{{Name: "blob", Value: args[1]}}
			if override, ok := meta[CodeOverTombstoneArg]; ok {
				out = append(out, Arg{Name: CodeOverTombstoneArg, Value: override})
			}
			return Request{Target: args[0], Args: out}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			override, err := overTombstone(j.Request)
			if err != nil {
				return CapResult{}, err
			}
			if err := j.CheckTombstone(j.Request.Target, override); err != nil {
				return CapResult{}, err
			}
			blob := j.Request.Get("blob")
			if !j.Store.Has(blob) {
				return CapResult{}, fmt.Errorf("%w: %s", ErrNoBlob, blob)
			}
			body, err := j.Store.Get(blob)
			if err != nil {
				return CapResult{}, err
			}
			text, _, err := j.Text(j.Request.Target)
			if err != nil {
				return CapResult{}, err
			}
			m := Mutation{
				Path: j.Request.Target, Args: j.Request.Args,
				Before: text, After: string(body), BeforeBlob: j.World[j.Request.Target], AfterBlob: blob,
			}
			return CapResult{Mutation: m, Changes: m.changes()}, nil
		},
		Inverse: func(m Mutation) (string, error) {
			if !m.Existed() {
				return "delete_path " + m.Path, nil
			}
			if m.Before == m.After {
				return "", nil
			}
			return ContentRestore(m, "")
		},
	})

	registerCapability("edit", &Capability{
		Prefix: "edit", Tool: "Edit", Permission: PermWrite, Name: "edit",
		Mutates: true, Meta: []string{"replace_all", "mode"},
		Summary: `string replace (unique old_string, @replace_all) or line span (edit <path> <line> <to> "<text>", 1-based, inclusive)`,
		Translate: func(args []string, meta map[string]string) (Request, error) {
			if len(args) == 0 {
				return Request{}, fmt.Errorf(`usage: edit <path> "<old>" "<new>" or edit <path> <line> <to> "<text>"`)
			}
			target, rest := args[0], args[1:]
			mode := meta["mode"]
			if raw, ok := meta["mode"]; ok && raw != "text" {
				return Request{}, fmt.Errorf("@mode only supports text, got %q", raw)
			}

			numeric := len(rest) >= 2 && IsLine(rest[1])
			if numeric && mode != "text" {
				if _, ok := meta["replace_all"]; ok {
					// A flag that cannot apply to the chosen form is refused, not
					// ignored: the caller asked for something this form does not
					// do, and quietly editing once would be the wrong answer.
					return Request{}, fmt.Errorf(
						`@replace_all applies to the string form, not to a line span (edit <path> <line> <to> "<text>")`)
				}
				if len(rest) != 3 {
					return Request{}, fmt.Errorf(`usage: edit <path> <line> <to> "<text>" (got %d arguments)`, len(rest)+1)
				}
				return Request{Target: target, Args: []Arg{
					{Name: "line", Value: rest[0]},
					{Name: "to", Value: rest[1]},
					{Name: "data", Value: rest[2]},
				}}, nil
			}
			if len(rest) != 2 {
				return Request{}, fmt.Errorf(`usage: edit <path> "<old>" "<new>"`)
			}
			out := []Arg{
				{Name: "old_string", Value: rest[0]},
				{Name: "new_string", Value: rest[1]},
			}
			if _, ok := meta["replace_all"]; ok {
				value, err := Flag(meta, "replace_all", false)
				if err != nil {
					return Request{}, err
				}
				out = append(out, Arg{Name: "replace_all", Value: strconv.FormatBool(value)})
			}
			if mode == "text" {
				out = append(out, Arg{Name: "mode", Value: mode})
			}
			return Request{Target: target, Args: out}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			before, existed, err := j.Text(j.Request.Target)
			if err != nil {
				return CapResult{}, err
			}
			if !existed {
				return CapResult{}, fmt.Errorf("%w: %s", ErrNoBlob, j.Request.Target)
			}
			after, err := ApplyEdit(before, j.Request)
			if err != nil {
				return CapResult{}, err
			}
			after = string(NormalizeNewlines([]byte(after)))
			blob, err := j.Store.Put([]byte(after))
			if err != nil {
				return CapResult{}, err
			}
			m := Mutation{
				Path: j.Request.Target, Args: j.Request.Args,
				Before: before, After: after, BeforeBlob: j.World[j.Request.Target], AfterBlob: blob,
			}
			return CapResult{Mutation: m, Changes: m.changes()}, nil
		},
		Inverse: func(m Mutation) (string, error) {
			if m.Before == m.After {
				return "", nil
			}
			line, to, data := m.arg("line"), m.arg("to"), m.arg("data")
			if line == "" || to == "" || !hasArg(m.Args, "data") {
				return ContentRestore(m, "")
			}
			start, err := LineNumber(line, "edit line")
			if err != nil {
				return ContentRestore(m, "")
			}
			produced := 0
			if data != "" {
				produced = len(strings.Split(data, "\n"))
			}
			if produced == 0 {
				// A pure deletion has no span to swap back: `edit` cannot
				// insert several lines, and deleting through the end of the
				// file leaves no preceding line to anchor on.
				return ContentRestore(m, "")
			}
			end, err := LineNumber(to, "edit to")
			if err != nil {
				return ContentRestore(m, "")
			}
			lines := SplitLines(m.Before)
			if start-1 < 0 || end > len(lines) {
				return ContentRestore(m, "")
			}
			old := strings.Join(lines[start-1:end], "\n")
			if old == "" {
				// `edit p 2 2 ""` deletes the span; it does not replace it with
				// an empty line, so it cannot restore one.
				return ContentRestore(m, "")
			}
			// The forward command's line numbers describe the text before the
			// change; the inverse must target the produced span, which has a
			// different length at the same start.
			return SpanCommand(m.Path, start, start+produced-1, old)
		},
	})

	registerCapability("insert", &Capability{
		Prefix: "insert", Tool: "Insert", Permission: PermWrite, Name: "insert",
		Mutates: true,
		Summary: `insert <path> <line> "<text>": the new line becomes line <line> (1-based, line=1 is the head)`,
		Translate: func(args []string, _ map[string]string) (Request, error) {
			if len(args) != 3 {
				return Request{}, fmt.Errorf(`usage: insert <path> <line> "<text>"`)
			}
			if !IsLine(args[1]) {
				return Request{}, fmt.Errorf("insert line must be a non-negative integer, got %q", args[1])
			}
			return Request{Target: args[0], Args: []Arg{
				{Name: "line", Value: args[1]},
				{Name: "data", Value: args[2]},
			}}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			before, existed, err := j.Text(j.Request.Target)
			if err != nil {
				return CapResult{}, err
			}
			if !existed {
				before = ""
			}
			line, err := LineNumber(j.Request.Get("line"), "insert line")
			if err != nil {
				return CapResult{}, err
			}
			after, err := InsertLine(before, line, string(NormalizeNewlines([]byte(j.Request.Get("data")))))
			if err != nil {
				return CapResult{}, err
			}
			blob, err := j.Store.Put([]byte(after))
			if err != nil {
				return CapResult{}, err
			}
			m := Mutation{
				Path: j.Request.Target, Args: j.Request.Args,
				Before: before, After: after, BeforeBlob: j.World[j.Request.Target], AfterBlob: blob,
			}
			return CapResult{Mutation: m, Changes: m.changes()}, nil
		},
		Inverse: func(m Mutation) (string, error) {
			if m.Before == m.After {
				return "", nil
			}
			// insert only adds a line, so undoing it is deleting that line. An
			// empty edit body means "delete this span", which is exactly right.
			start, err := LineNumber(m.arg("line"), "insert line")
			if err != nil {
				return ContentRestore(m, "")
			}
			return SpanCommand(m.Path, start, start, "")
		},
	})

	registerCapability("append", &Capability{
		Prefix: "append", Tool: "Append", Permission: PermWrite, Name: "append",
		Mutates: true, Meta: []string{CodeOverTombstoneArg},
		Summary: "append text to the end of a file, adding no newline of its own",
		Translate: func(args []string, meta map[string]string) (Request, error) {
			if len(args) != 2 {
				return Request{}, fmt.Errorf(`usage: append <path> "<text>"`)
			}
			out := []Arg{{Name: "data", Value: args[1]}}
			if override, ok := meta[CodeOverTombstoneArg]; ok {
				out = append(out, Arg{Name: CodeOverTombstoneArg, Value: override})
			}
			return Request{Target: args[0], Args: out}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			override, err := overTombstone(j.Request)
			if err != nil {
				return CapResult{}, err
			}
			if err := j.CheckTombstone(j.Request.Target, override); err != nil {
				return CapResult{}, err
			}
			before, existed, err := j.Text(j.Request.Target)
			if err != nil {
				return CapResult{}, err
			}
			if !existed {
				before = ""
			}
			after := before + string(NormalizeNewlines([]byte(j.Request.Get("data"))))
			blob, err := j.Store.Put([]byte(after))
			if err != nil {
				return CapResult{}, err
			}
			m := Mutation{
				Path: j.Request.Target, Args: j.Request.Args,
				Before: before, After: after, BeforeBlob: j.World[j.Request.Target], AfterBlob: blob,
			}
			return CapResult{Mutation: m, Changes: m.changes()}, nil
		},
		Inverse: func(m Mutation) (string, error) {
			if m.Before == m.After {
				return "", nil
			}
			if !m.Existed() {
				return "delete_path " + m.Path, nil
			}
			if !strings.HasPrefix(m.After, m.Before) {
				// Defensive: appending must not rewrite the prefix. If it ever
				// did, whole-file restore is still byte-exact.
				return ContentRestore(m, "")
			}
			tail := strings.TrimPrefix(m.After, m.Before)
			beforeLines := SplitLines(m.Before)
			afterLines := SplitLines(m.After)
			oldLast := len(beforeLines)

			if strings.HasPrefix(tail, "\n") && oldLast+1 <= len(afterLines) {
				// Whole-line append: delete the lines that appeared.
				return SpanCommand(m.Path, oldLast+1, len(afterLines), "")
			}
			if oldLast < 1 {
				return ContentRestore(m, "")
			}
			last := beforeLines[oldLast-1]
			if last == "" {
				// The old text ended with a newline, so its "last line" is an
				// empty line, and `edit` cannot write "replace with an empty
				// line".
				return ContentRestore(m, "")
			}
			return SpanCommand(m.Path, oldLast, len(afterLines), last)
		},
	})
}

// arg reads a named argument from a mutation.
func (m Mutation) arg(name string) string {
	for _, arg := range m.Args {
		if arg.Name == name {
			return arg.Value
		}
	}
	return ""
}

func hasArg(args []Arg, name string) bool {
	for _, arg := range args {
		if arg.Name == name {
			return true
		}
	}
	return false
}

// changes renders a mutation as frame changes.
func (m Mutation) changes() []Change {
	var out []Change
	if m.BeforeBlob != m.AfterBlob {
		out = append(out, Change{Path: m.Path, Before: m.BeforeBlob, After: m.AfterBlob})
	}
	if m.DestPath != "" && m.DestBeforeBlob != m.DestAfterBlob {
		out = append(out, Change{Path: m.DestPath, Before: m.DestBeforeBlob, After: m.DestAfterBlob})
	}
	return out
}
